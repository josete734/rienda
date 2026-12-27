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
    private bool exiting;

    private static string Local(string en, string es) {
        return CultureInfo.CurrentUICulture.TwoLetterISOLanguageName == "es" ? es : en;
    }

    private RiendaHost()
    {
        dispatcher.CreateControl();
        var menu = new ContextMenuStrip();
        menu.Items.Add(Local("Open Rienda", "Abrir Rienda"), null, (s, e) => Send("open"));
        menu.Items.Add(Local("Stop and pause", "Detener y pausar"), null, (s, e) => Send("stop"));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add(Local("Quit", "Salir"), null, (s, e) => ExitThread());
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
        if (args.Reason == SessionSwitchReason.SessionLock || args.Reason == SessionSwitchReason.RemoteDisconnect ||
            args.Reason == SessionSwitchReason.ConsoleDisconnect) Send("stop");
    }
    private void OnPower(object sender, PowerModeChangedEventArgs args) {
        if (args.Mode == PowerModes.Suspend) Send("stop");
    }
    private void Send(string value) { Write(new Map { { "op", value } }); }
    private void Write(Map value)
    {
        lock (gate) {
            try { input.WriteLine(new JavaScriptSerializer().Serialize(value)); }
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
                    if (!exiting && core.HasExited && core.ExitCode != 0) Failure();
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
                catch (Exception) { Failure(); }
            }
        }
        if (message.ContainsKey("status"))
        {
            string state = message["status"] as string;
            string label = Local("No window shared", "Sin ventanas compartidas");
            switch (state) {
                case "control": label = Local("Control active", "Control activo"); break;
                case "read": label = Local("Read-only access", "Acceso de lectura"); break;
                case "paused": label = Local("Paused", "En pausa"); break;
                case "pending": label = Local("Review a request", "Revisa una solicitud"); break;
            }
            tray.Text = "Rienda · " + label;
            if (state == "pending" || state == "control" || state == "read")
                tray.ShowBalloonTip(4500, "Rienda", label, ToolTipIcon.Info);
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

    private static void Failure()
    {
        MessageBox.Show(Local("Open the complete Rienda folder and check port 47822.",
                              "Abre la carpeta completa de Rienda y comprueba el puerto 47822."),
                        "Rienda", MessageBoxButtons.OK, MessageBoxIcon.Error);
    }

    [STAThread]
    public static void Main()
    {
        Application.EnableVisualStyles();
        Application.SetCompatibleTextRenderingDefault(false);
        try { Application.Run(new RiendaHost()); }
        catch (Exception) { Failure(); }
    }
}
