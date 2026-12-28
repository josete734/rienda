import AppKit
import SwiftUI

// Only the desktop owner can pause this queue. Never pass desktop credentials
// or job bodies over the panel's HTTP endpoints.
private struct TaskQueue: Decodable, Sendable {
    struct Job: Decodable, Identifiable, Sendable {
        let id, task, state, created: String
        var active: Bool { ["queued", "running", "stopping"].contains(state) }
        var date: Date? {
            let format = Date.ISO8601FormatStyle(includingFractionalSeconds: true)
            return (try? format.parse(created)) ?? (try? Date.ISO8601FormatStyle().parse(created))
        }
    }
    let paused: Bool
    let jobs: [Job]?

    enum Failure: Error { case unavailable }

    static func command(_ args: [String], input: String? = nil) throws -> Data {
        let process = Process()
        process.executableURL = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/rienda-tasks")
        process.arguments = args
        let output = Pipe(), source = Pipe()
        process.standardOutput = output
        process.standardError = FileHandle.nullDevice
        process.standardInput = source
        try process.run()
        if let input { try source.fileHandleForWriting.write(contentsOf: Data(input.utf8)) }
        try source.fileHandleForWriting.close()
        let data = output.fileHandleForReading.readDataToEndOfFile()
        process.waitUntilExit()
        guard process.terminationStatus == 0 else { throw Failure.unavailable }
        return data
    }
}

struct TaskPanel: View {
    @ObservedObject var host: DesktopHost
    @State private var queue: TaskQueue?
    @State private var busy = false
    @State private var error: String?
    @State private var confirmPause = false
    @State private var compose = false
    @State private var text = ""
    private var jobs: [TaskQueue.Job] { queue?.jobs ?? [] }
    private var paused: Bool { queue?.paused != false }
    private func tr(_ en: String, _ es: String) -> String { host.label(en, es) }

    // Refreshing after a successful submission may fail independently. Clear
    // the composer as soon as the job is queued, never resubmit on refresh.
    @MainActor private func update(_ args: [String] = [], input: String? = nil) async {
        guard !busy else { return }
        busy = true
        defer { busy = false }
        if !args.isEmpty {
            do {
                _ = try await Task.detached { try TaskQueue.command(args, input: input) }.value
                if input != nil { compose = false; text = "" }
            } catch {
                self.error = tr("Check the queue before trying again.", "Revisa la cola antes de volver a intentarlo.")
                return
            }
        }
        do {
            queue = try await Task.detached {
                try JSONDecoder().decode(TaskQueue.self, from: TaskQueue.command(["jobs"]))
            }.value
            error = nil
        } catch {
            self.error = tr("Could not read the queue.", "No se pudo leer la cola.")
        }
    }

    private func title(_ job: TaskQueue.Job) -> String {
        switch job.task {
        case "checks": return tr("Rienda tests", "Pruebas de Rienda")
        case "report": return tr("PDF report", "Informe PDF")
        default: return job.task
        }
    }

    private func status(_ job: TaskQueue.Job) -> String {
        switch job.state {
        case "running": return tr("Running", "En marcha")
        case "queued": return tr("Queued", "En espera")
        case "done": return tr("Completed", "Terminado")
        case "stopping": return tr("Stopping", "Deteniendo")
        case "cancelled": return tr("Cancelled", "Cancelado")
        case "timeout": return tr("Timed out", "Tiempo agotado")
        case "interrupted": return tr("Interrupted", "Interrumpido")
        default: return tr("Failed", "Falló")
        }
    }

    private func reveal(_ job: TaskQueue.Job) {
        guard job.id.range(of: "^[a-f0-9]{24}$", options: .regularExpression) != nil,
              let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first else { return }
        let url = base.appendingPathComponent("Rienda Tasks/\(job.id)/report.pdf")
        NSWorkspace.shared.activateFileViewerSelecting([url])
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text(tr("Background tasks", "Tareas en segundo plano")).font(.title2.bold())
                Spacer()
                Button { Task { await update() } } label: { Image(systemName: "arrow.clockwise") }
                    .accessibilityLabel(tr("Refresh", "Actualizar"))
                Button(paused ? tr("Resume", "Reanudar") : tr("Pause all", "Pausar todo")) {
                    if paused { Task { await update(["resume"]) } } else { confirmPause = true }
                }.disabled(queue == nil)
            }
            Text(paused && queue != nil
                 ? tr("Paused. Resume to accept new jobs.", "En pausa. Reanuda para aceptar nuevos encargos.")
                 : tr("Jobs continue when you lock the screen or quit Rienda. Pause them here.",
                      "Las tareas continúan al bloquear el Mac o salir de Rienda. Puedes pausarlas aquí."))
                .foregroundStyle(.secondary).fixedSize(horizontal: false, vertical: true)
            if let error, !compose { Text(error).foregroundStyle(.red) }
            List {
                ForEach(jobs.reversed()) { job in
                    HStack(spacing: 12) {
                        Image(systemName: job.task == "report" ? "doc.text" : "checklist")
                            .foregroundStyle(.secondary)
                        VStack(alignment: .leading) {
                            Text(title(job)).fontWeight(.medium)
                            HStack {
                                Text(String(job.id.prefix(8))).monospaced()
                                if let date = job.date { Text(date.formatted(date: .abbreviated, time: .shortened)) }
                            }.font(.caption).foregroundStyle(.secondary)
                        }
                        Spacer()
                        Text(status(job)).foregroundStyle(job.state == "done" ? Color.green : Color.secondary)
                        if job.active && job.state != "stopping" {
                            Button(tr("Cancel", "Cancelar"), role: .destructive) {
                                Task { await update(["stop", job.id]) }
                            }
                        } else if job.task == "report" && job.state == "done" {
                            Button(tr("Show PDF", "Ver PDF")) { reveal(job) }
                        }
                    }.padding(.vertical, 5)
                }
            }.listStyle(.inset)
            .overlay {
                if jobs.isEmpty && queue != nil {
                    ContentUnavailableView(tr("No tasks yet", "Aún no hay tareas"), systemImage: "checklist")
                }
            }
            HStack {
                Button(tr("Run tests", "Ejecutar pruebas")) { Task { await update(["run", "checks"]) } }
                Spacer()
                Button(tr("New report…", "Nuevo informe…")) { compose = true }.buttonStyle(.borderedProminent)
            }.disabled(paused)
        }.padding(20).frame(minWidth: 560, minHeight: 350).disabled(busy)
        .confirmationDialog(tr("Cancel all jobs and pause?", "¿Cancelar todas las tareas y pausar?"), isPresented: $confirmPause) {
            Button(tr("Cancel all and pause", "Cancelar todo y pausar"), role: .destructive) {
                Task { await update(["pause"]) }
            }
        }
        .sheet(isPresented: $compose) {
            VStack(alignment: .leading, spacing: 12) {
                Text(tr("New PDF report", "Nuevo informe PDF")).font(.headline)
                Text(tr("First line is the title. Trusted agents can see a preview. Leave out sensitive information.",
                        "La primera línea será el título. Los agentes conectados pueden ver una vista previa. Evita datos sensibles."))
                    .foregroundStyle(.secondary).fixedSize(horizontal: false, vertical: true)
                TextEditor(text: $text).font(.body).frame(height: 180)
                if let error { Text(error).foregroundStyle(.red) }
                HStack {
                    Text("\(text.utf8.count) / 8192 B").font(.caption).monospacedDigit()
                    Spacer()
                    Button(tr("Cancel", "Cancelar")) { compose = false; text = "" }.keyboardShortcut(.cancelAction)
                    Button(tr("Create PDF", "Crear PDF")) {
                        Task { await update(["run", "report"], input: text) }
                    }.disabled(text.utf8.count > 8192 || text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                    .keyboardShortcut(.defaultAction)
                }
            }.padding(20).frame(width: 475).disabled(busy).interactiveDismissDisabled(busy)
        }
        .task {
            await update()
            while !Task.isCancelled {
                let active = jobs.contains(where: \.active)
                do { try await Task.sleep(for: .seconds(active ? 1 : 15)) } catch { break }
                if !compose { await update() }
            }
        }
    }
}
