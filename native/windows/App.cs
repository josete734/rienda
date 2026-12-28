using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Text;
using System.Threading;
using System.Web.Script.Serialization;
using System.Windows.Forms;
using Microsoft.Win32;
using Map = System.Collections.Generic.Dictionary<string, object>;

internal sealed class RiendaHost : ApplicationContext
{
    private readonly NotifyIcon tray;
    private readonly Control dispatcher = new Control();
    private readonly Process core = new Process();
    private readonly StreamWriter input;
    private readonly object gate = new object();
    private readonly JavaScriptSerializer encoder = new JavaScriptSerializer { MaxJsonLength = 8388608 };
    private readonly ToolStripItem open, pause, quit;
    private static string language = "auto";
    private string phase = "idle";
    private bool exiting;

    // The tray follows the language chosen in the panel.
    private static string Local(string en, string es) {
        string code = language == "auto" ? CultureInfo.CurrentUICulture.TwoLetterISOLanguageName : language;
        return code == "es" ? es : en;
    }
    private void Translate() {
        open.Text = Local("Open Rienda", "Abrir Rienda");
        pause.Text = Local("Stop and pause", "Detener y pausar");
        quit.Text = Local("Quit", "Salir");
    }

    private RiendaHost()
    {
        dispatcher.CreateControl();
        var menu = new ContextMenuStrip();
        open = menu.Items.Add("", null, (s, e) => Send("open"));
        pause = menu.Items.Add("", null, (s, e) => Send("stop"));
        menu.Items.Add(new ToolStripSeparator());
        quit = menu.Items.Add("", null, (s, e) => ExitThread());
        Translate();
        tray = new NotifyIcon {
            Text = "Rienda",
            Icon = Icon.ExtractAssociatedIcon(Application.ExecutablePath) ?? SystemIcons.Application,
            ContextMenuStrip = menu
        };
        tray.DoubleClick += (s, e) => Send("open");
        tray.BalloonTipClicked += (s, e) => Send("open");

        var file = Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "Runtime", "rienda-core.exe");
        core.StartInfo = new ProcessStartInfo(file, "--desktop") {
            UseShellExecute = false, CreateNoWindow = true,
            RedirectStandardInput = true, RedirectStandardOutput = true, StandardOutputEncoding = Encoding.UTF8
        };
        core.Start();
        input = new StreamWriter(core.StandardInput.BaseStream, new UTF8Encoding(false)) { AutoFlush = true };
        tray.Visible = true;
        SystemEvents.SessionSwitch += OnSessionSwitch;
        SystemEvents.PowerModeChanged += OnPower;
        var worker = new Thread(Receive);
        worker.IsBackground = true;
        worker.SetApartmentState(ApartmentState.MTA);
        worker.Start();
    }

    private void OnSessionSwitch(object sender, SessionSwitchEventArgs args) {
        switch (args.Reason) {
            case SessionSwitchReason.SessionLock:
            case SessionSwitchReason.RemoteDisconnect:
            case SessionSwitchReason.ConsoleDisconnect: Send("lock"); break;
            case SessionSwitchReason.SessionUnlock:
            case SessionSwitchReason.RemoteConnect:
            case SessionSwitchReason.ConsoleConnect: Unlock(); break;
        }
    }
    private void OnPower(object sender, PowerModeChangedEventArgs args) {
        if (args.Mode == PowerModes.Suspend) Send("lock");
        else if (args.Mode == PowerModes.Resume) Unlock();
    }
    // Waking or reconnecting can still end at the sign-in screen, and the desktop takes a moment to settle.
    private void Unlock() {
        ThreadPool.QueueUserWorkItem(state => {
            for (int attempt = 0; attempt < 5; attempt++) {
                Thread.Sleep(1000);
                if (AccessibilityBridge.Locked()) continue;
                Send("unlock");
                return;
            }
        });
    }
    private void Send(string value) { Write(new Map { { "op", value } }); }
    private void Write(Map value)
    {
        lock (gate) {
            try { input.WriteLine(encoder.Serialize(value)); }
            catch (IOException) { }
            catch (ObjectDisposedException) { }
        }
    }

    private void Receive()
    {
        var bridge = new AccessibilityBridge();
        var json = new JavaScriptSerializer();
        try
        {
            string line;
            while ((line = core.StandardOutput.ReadLine()) != null)
            {
                var message = json.Deserialize<Map>(line);
                if (message.ContainsKey("id"))
                {
                    var reply = bridge.Handle(message);
                    reply["id"] = message["id"];
                    Write(reply);
                }
                else dispatcher.BeginInvoke(new Action(() => Display(message)));
            }
        }
        catch (Exception) { /* Terminate on a malformed or closed native pipe. */ }
        if (!dispatcher.IsDisposed)
        {
            try {
                dispatcher.BeginInvoke(new Action(() => {
                    if (!exiting && core.WaitForExit(3000) && core.ExitCode != 0) Failure(core.ExitCode);
                    ExitThread();
                }));
            } catch (InvalidOperationException) { }
        }
    }

    private void Display(Map message)
    {
        if (message.ContainsKey("url"))
        {
            string link = message["url"] as string;
            Uri uri;
            if (link != null && Uri.TryCreate(link, UriKind.Absolute, out uri) &&
                uri.Scheme == "http" && uri.Host == "127.0.0.1" && uri.Port >= 1024 && uri.Port != 47822 &&
                uri.UserInfo == "" && uri.AbsolutePath == "/" && uri.Query == "" &&
                uri.Fragment.StartsWith("#open/", StringComparison.Ordinal))
            {
                try { Process.Start(new ProcessStartInfo(uri.AbsoluteUri) { UseShellExecute = true }); }
                catch (Exception) { Alert(Local("Windows couldn't open your default browser.", "Windows no ha podido abrir tu navegador.")); }
            }
        }
        if (message.ContainsKey("status"))
        {
            string state = message["status"] as string;
            if (message.ContainsKey("language")) language = message["language"] as string;
            Translate();
            string label = Local("No window shared", "Sin ventanas compartidas");
            switch (state) {
                case "control_images": label = Local("Control and screenshots", "Control y capturas"); break;
                case "read_images": label = Local("Read and screenshots", "Lectura y capturas"); break;
                case "visual": label = Local("Sharing images", "Compartiendo imágenes"); break;
                case "control": label = Local("Control active", "Control activo"); break;
                case "read": label = Local("Read-only access", "Acceso de lectura"); break;
                case "paused": label = Local("Paused", "En pausa"); break;
                case "pending": label = Local("Review a request", "Revisa una solicitud"); break;
            }
            tray.Text = "Rienda · " + label;
            if (state != phase && (state.EndsWith("_images") || state == "visual" || state == "pending" || state == "control" || state == "read"))
                tray.ShowBalloonTip(4500, "Rienda", label, ToolTipIcon.Info);
            phase = state;
        }
    }

    protected override void ExitThreadCore()
    {
        if (exiting) return;
        exiting = true;
        SystemEvents.SessionSwitch -= OnSessionSwitch;
        SystemEvents.PowerModeChanged -= OnPower;
        Send("quit");
        if (!core.HasExited && !core.WaitForExit(3000)) core.Kill();
        tray.Visible = false;
        tray.Dispose();
        dispatcher.Dispose();
        base.ExitThreadCore();
    }

    // The core exits with 3 when its port is taken and 4 when it can't read the settings.
    private static void Failure(int code)
    {
        if (code == 3) Alert(Local("Another app is using port 47822. Close it and open Rienda again.",
                                   "Otra aplicación usa el puerto 47822. Ciérrala y vuelve a abrir Rienda."));
        else if (code == 4) Alert(Local("Rienda can't read its settings. Move or delete this file and open Rienda again.",
                                        "Rienda no puede leer sus ajustes. Mueve o borra este archivo y vuelve a abrir Rienda.")
                                  + "\n\n%AppData%\\Rienda\\settings.json");
        else Alert(Local("Rienda has stopped. Open it again. If this keeps happening, extract the complete ZIP again and keep the Runtime folder next to Rienda.exe.",
                         "Rienda se ha detenido. Vuelve a abrirla. Si sigue ocurriendo, extrae de nuevo el ZIP completo y deja la carpeta Runtime junto a Rienda.exe."));
    }
    private static void Alert(string text)
    {
        MessageBox.Show(text, "Rienda", MessageBoxButtons.OK, MessageBoxIcon.Error);
    }

    [STAThread]
    public static void Main()
    {
        Application.EnableVisualStyles();
        Application.SetCompatibleTextRenderingDefault(false);
        try { Application.Run(new RiendaHost()); }
        catch (Exception) { Failure(1); }
    }
}
