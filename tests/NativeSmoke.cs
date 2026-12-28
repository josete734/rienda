// Run only on a disposable Windows CI desktop. The fixture has no external data.
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Threading;
using System.Windows.Forms;
using Map = System.Collections.Generic.Dictionary<string, object>;

public class NativeSmoke
{
    private const string Title = "Paper Boat Test";
    private static volatile bool clicked;
    private static volatile bool edited;

    private static Form window;

    private static void Fixture()
    {
        window = new Form { Text = Title, Width = 410, Height = 210 };
        var button = new Button { Text = "Light", Left = 15, Top = 15, Width = 120 };
        var field = new TextBox { Left = 15, Top = 55, Width = 220, AccessibleName = "Note", Text = "Draft" };
        var password = new TextBox { Left = 15, Top = 95, Width = 220, AccessibleName = "Secret",
            UseSystemPasswordChar = true, Text = "hidden-test-value" };
        button.Click += (s, e) => { clicked = true; };
        field.TextChanged += (s, e) => { edited = field.Text == "Ready"; };
        window.Controls.AddRange(new Control[] { button, field, password });
        window.FormClosed += (s,e) => { Environment.ExitCode = clicked && edited ? 0 : 1; };
        Application.Run(window);
    }

    private static List<Map> Read(AccessibilityBridge bridge, string key)
    {
        var result = bridge.Handle(new Map { { "op", "read" }, { "window", key } });
        if (result.ContainsKey("error")) throw new Exception("Read: " + result["error"]);
        var items = (List<Map>)result["controls"];
        foreach (var item in items)
            if ((string)item["value"] == "hidden-test-value") throw new Exception("Protected text exposed");
        return items;
    }

    [MTAThread]
    public static int Main(string[] args)
    {
        if (args.Length > 0) { Fixture(); return Environment.ExitCode; }
        var fixture = new ProcessStartInfo(Application.ExecutablePath, "window") {
            UseShellExecute = false, CreateNoWindow = true
        };
        using (var child = Process.Start(fixture))
        {
            try
            {
                // A console-subsystem test binary cannot use WaitForInputIdle.
                // Wait for the actual Forms window to appear in UI Automation.
                var adapter = new AccessibilityBridge();
                string key = "";
                for (int attempt = 0; attempt < 30 && key == ""; attempt++)
                {
                    Thread.Sleep(300);
                    if (child.HasExited) throw new Exception("Fixture quit before showing its window");
                    var windows = adapter.Handle(new Map { { "op", "windows" } });
                    if (windows.ContainsKey("error") && (string)windows["error"] == "locked")
                    {
                        Console.WriteLine("No interactive input desktop. Confirmed locked refusal. Native actions skipped.");
                        return 0;
                    }
                    foreach (var item in (List<Map>)windows["windows"])
                        if ((string)item["title"] == Title) key = (string)item["id"];
                }
                if (key == "") throw new Exception("Fixture not found by UI Automation");
                var capture = adapter.Handle(new Map { { "op","screenshot" }, { "window",key } });
                if (!capture.ContainsKey("image")) throw new Exception("Window capture failed");
                byte[] jpeg = Convert.FromBase64String((string)capture["image"]);
                if (jpeg.Length < 4 || jpeg[0] != 0xff || jpeg[1] != 0xd8 ||
                    jpeg[jpeg.Length - 2] != 0xff || jpeg[jpeg.Length - 1] != 0xd9)
                    throw new Exception("Invalid JPEG or trailing buffer contents");
                var controls = Read(adapter, key);
                var button = controls.Find(x => (string)x["name"] == "Light" && (bool)x["press"]);
                if (button == null) throw new Exception("Missing button");
                var press = new Map { { "op","press" }, { "window",key }, { "ref",button["ref"] } };
                if (adapter.Handle(press).ContainsKey("error")) throw new Exception("Invoke failed");
                if (!adapter.Handle(press).ContainsKey("error")) throw new Exception("Reference replay");
                Thread.Sleep(200);
                var edit = Read(adapter, key).Find(x => (bool)x["edit"] && (string)x["value"] == "Draft");
                if (edit == null) throw new Exception("Missing text field");
                var set = new Map { { "op","fill" }, { "window",key }, { "ref",edit["ref"] }, { "value","Ready" } };
                if (adapter.Handle(set).ContainsKey("error")) throw new Exception("Edit failed");
                if (!Read(adapter,key).Exists(x => (string)x["value"] == "Ready")) throw new Exception("Edit not applied");
                child.Refresh();
                if (!child.CloseMainWindow()) throw new Exception("Could not close the fixture");
                if (!child.WaitForExit(3000) || child.ExitCode != 0) throw new Exception("Native actions did not reach fixture");
                Console.WriteLine("Windows UI Automation: window, read, invoke, edit, secure field and reference invalidation passed.");
                return 0;
            }
            finally { if (!child.HasExited) child.Kill(); }
        }
    }
}
