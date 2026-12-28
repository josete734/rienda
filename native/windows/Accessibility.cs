using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Imaging;
using System.IO;
using System.Runtime.InteropServices;
using System.Text;
using System.Windows.Automation;
using Map = System.Collections.Generic.Dictionary<string, object>;

// Called on one MTA thread. References are AutomationElements, not coordinates.
// An unavailable pattern or an unrecognizable target always fails closed.
internal sealed class AccessibilityBridge
{
    [DllImport("user32.dll", SetLastError = true)]
    private static extern IntPtr OpenInputDesktop(uint flags, bool inherit, uint access);
    [DllImport("user32.dll", SetLastError = true)]
    private static extern bool CloseDesktop(IntPtr desktop);
    [DllImport("user32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    private static extern bool GetUserObjectInformation(IntPtr handle, int index, StringBuilder info, int bytes, out int needed);

    [DllImport("user32.dll")]
    private static extern bool PrintWindow(IntPtr hwnd, IntPtr hdc, uint flags);
    [DllImport("user32.dll")]
    private static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
    [DllImport("user32.dll")]
    private static extern bool IsIconic(IntPtr hwnd);

    // Ask the chosen HWND to paint its own contents. Never copy a screen region.
    private static Map Capture(Root root)
    {
        var info = root.Window.Current;
        IntPtr hwnd = new IntPtr(info.NativeWindowHandle);
        uint pid;
        if (hwnd == IntPtr.Zero || IsIconic(hwnd) || GetWindowThreadProcessId(hwnd, out pid) == 0 ||
            pid != root.Pid || Locked()) return Error("closed");
        var bounds = info.BoundingRectangle;
        int w = (int)bounds.Width, h = (int)bounds.Height;
        if (w < 1 || h < 1 || w > 8192 || h > 8192 || (long)w * h > 24000000) return Error("capture_unavailable");
        using (var original = new Bitmap(w, h, PixelFormat.Format24bppRgb))
        {
            using (var g = Graphics.FromImage(original))
            {
                IntPtr dc = g.GetHdc();
                try { if (!PrintWindow(hwnd, dc, 2)) return Error("capture_unavailable"); }
                finally { g.ReleaseHdc(dc); }
            }
            if (Locked() || IsIconic(hwnd) || GetWindowThreadProcessId(hwnd, out pid) == 0 || pid != root.Pid ||
                root.Window.Current.NativeWindowHandle != info.NativeWindowHandle ||
                Text(root.Window.Current.Name, 160) != root.Title) return Error("closed");
            if (w <= 1920 && h <= 1920) return EncodeJpeg(original);
            double scale = 1920.0 / Math.Max(w, h);
            using (var scaled = new Bitmap(original, Math.Max(1, (int)(w * scale)), Math.Max(1, (int)(h * scale))))
                return EncodeJpeg(scaled);
        }
    }

    private static Map EncodeJpeg(Bitmap image)
    {
        using (var bytes = new MemoryStream())
        {
            image.Save(bytes, ImageFormat.Jpeg);
            if (bytes.Length > 3 * 1024 * 1024) return Error("capture_unavailable");
            return new Map { { "image", Convert.ToBase64String(bytes.GetBuffer(), 0, (int)bytes.Length) } };
        }
    }

    private sealed class Root
    {
        public AutomationElement Window;
        public int Pid;
        public string Title;
    }
    private sealed class Target
    {
        public AutomationElement Node;
        public string Window;
        public string Label;
        public ControlType Role;
    }

    private Dictionary<string, Root> windows = new Dictionary<string, Root>();
    private readonly Dictionary<string, Target> controls = new Dictionary<string, Target>();
    private readonly TreeWalker walker = TreeWalker.ControlViewWalker;
    private readonly Stopwatch clock = new Stopwatch();
    private int visited;
    private bool limited, truncated;
    internal static bool Locked()
    {
        IntPtr desktop = OpenInputDesktop(0, false, 1);
        if (desktop == IntPtr.Zero) return true;
        try
        {
            int required;
            StringBuilder name = new StringBuilder(128);
            return !GetUserObjectInformation(desktop, 2, name, 256, out required)
                || !String.Equals(name.ToString(), "Default", StringComparison.OrdinalIgnoreCase);
        }
        finally { CloseDesktop(desktop); }
    }

    private static Map Error(string code) { return new Map { { "error", code } }; }
    private static string Text(string value, int size)
    {
        if (String.IsNullOrEmpty(value)) return "";
        if (value.Length <= size) return value;
        if (Char.IsHighSurrogate(value[size - 1])) size--;
        return value.Substring(0, size);
    }
    private static string Get(Map q, string key) { return q.ContainsKey(key) ? q[key] as string ?? "" : ""; }

    private Map ListWindows()
    {
        var next = new Dictionary<string, Root>();
        var list = new List<Map>();
        var condition = new PropertyCondition(AutomationElement.ControlTypeProperty, ControlType.Window);
        var all = AutomationElement.RootElement.FindAll(TreeScope.Children, condition);
        int self;
        using (var process = Process.GetCurrentProcess()) self = process.Id;
        foreach (AutomationElement element in all)
        {
            if (clock.ElapsedMilliseconds > 5200 || list.Count >= 80) break;
            try
            {
                var info = element.Current;
                int pid = info.ProcessId;
                if (info.IsOffscreen || pid <= 0 || pid == self ||
                    info.NativeWindowHandle == 0 || !info.IsEnabled) continue;
                string title = Text(info.Name, 160);
                if (String.IsNullOrWhiteSpace(title)) continue;
                string name;
                using (var app = Process.GetProcessById(pid)) name = app.ProcessName + ".exe";
                string id = Guid.NewGuid().ToString("N");
                foreach (var old in windows)
                {
                    if (old.Value.Pid == pid && old.Value.Title == title &&
                        Automation.Compare(element, old.Value.Window)) { id = old.Key; break; }
                }
                next[id] = new Root { Window = element, Pid = pid, Title = title };
                list.Add(new Map { { "id", id }, { "app", name }, { "title", title } });
            }
            catch (Exception) { /* A closed or inaccessible window is not a candidate. */ }
        }
        windows = next;
        controls.Clear();
        return new Map { { "windows", list } };
    }

    private static bool Sensitive(AutomationElement element)
    {
        var info = element.Current;
        if (info.IsPassword) return true;
        if (info.ControlType != ControlType.Edit && info.ControlType != ControlType.Document) return false;
        string label = (info.Name ?? "").ToLowerInvariant();
        return label.Contains("password") || label.Contains("contraseña") ||
               label.Contains("passcode") || label.Contains("one-time code");
    }

    private static bool CanInvoke(ControlType role)
    {
        return role == ControlType.Button || role == ControlType.CheckBox || role == ControlType.RadioButton;
    }

    private bool Belongs(AutomationElement node, Root root)
    {
        for (int i = 0; i < 28 && node != null; i++)
        {
            if (Automation.Compare(node, root.Window)) return true;
            if (node.Current.ControlType == ControlType.Window || Sensitive(node)) return false;
            node = walker.GetParent(node);
        }
        return false;
    }

    private void Walk(AutomationElement node, string id, List<Map> output, int depth)
    {
        if (depth > 25) { truncated = true; return; }
        if (++visited > 600 || output.Count >= 200 || clock.ElapsedMilliseconds > 5200) { limited = true; return; }
        var state = node.Current;
        var role = state.ControlType;
        if (depth > 0 && (state.IsOffscreen || role == ControlType.Window ||
            role == ControlType.TitleBar || Sensitive(node))) return;
        if (depth > 0)
        {
            string label = Text(state.Name, 160);
            string value = "";
            object pattern;
            bool enabled = state.IsEnabled;
            bool press = enabled && CanInvoke(role) &&
                (node.TryGetCurrentPattern(InvokePattern.Pattern, out pattern) ||
                 node.TryGetCurrentPattern(TogglePattern.Pattern, out pattern));
            bool scroll = enabled && node.TryGetCurrentPattern(ScrollPattern.Pattern, out pattern) &&
                ((ScrollPattern)pattern).Current.VerticallyScrollable;
            bool edit = false;
            if ((role == ControlType.Edit || role == ControlType.Document) &&
                node.TryGetCurrentPattern(ValuePattern.Pattern, out pattern))
            {
                var field = (ValuePattern)pattern;
                value = Text(field.Current.Value, 500);
                edit = role == ControlType.Edit && enabled && !field.Current.IsReadOnly;
            }
            else if (role == ControlType.Document && node.TryGetCurrentPattern(TextPattern.Pattern, out pattern))
                value = Text(((TextPattern)pattern).DocumentRange.GetText(500), 500);
            if (label.Length != 0 || value.Length != 0 || press || edit || scroll)
            {
                string key = (output.Count + 1).ToString();
                if (press || edit || scroll)
                    controls[key] = new Target { Node = node, Window = id, Label = label, Role = role };
                output.Add(new Map { { "ref", key }, { "role", role.ProgrammaticName.Replace("ControlType.", "") },
                    { "name", label }, { "value", value }, { "press", press }, { "edit", edit }, { "scroll", scroll } });
            }
        }
        if (limited) return;
        int n = 0;
        for (var child = walker.GetFirstChild(node); child != null; child = walker.GetNextSibling(child))
        {
            if (++n > 150) { truncated = true; break; }
            Walk(child, id, output, depth + 1);
            if (limited) break;
        }
    }

    public Map Handle(Map q)
    {
        clock.Restart();
        try
        {
            if (Locked()) return Error("locked");
            string op = Get(q, "op");
            if (op == "windows") return ListWindows();
            string id = Get(q, "window");
            Root root;
            if (!windows.TryGetValue(id, out root) || root.Window.Current.IsOffscreen ||
                root.Window.Current.ProcessId != root.Pid || !root.Window.Current.IsEnabled ||
                Text(root.Window.Current.Name, 160) != root.Title ||
                !Automation.Compare(walker.GetParent(root.Window), AutomationElement.RootElement))
                return Error("closed");
            if (op == "screenshot") return Capture(root);
            if (op == "read")
            {
                var output = new List<Map>();
                controls.Clear();
                limited = truncated = false;
                visited = 0;
                Walk(root.Window, id, output, 0);
                return new Map { { "controls", output }, { "truncated", limited || truncated } };
            }
            Target target;
            if (!controls.TryGetValue(Get(q, "ref"), out target) || target.Window != id) return Error("stale");
            controls.Clear();
            var node = target.Node;
            if (node.Current.IsOffscreen || !node.Current.IsEnabled || Sensitive(node) ||
                node.Current.ControlType != target.Role || Text(node.Current.Name, 160) != target.Label ||
                !Belongs(node, root) || Locked() || clock.ElapsedMilliseconds > 5200) return Error("stale");
            object pattern;
            if (op == "press" && CanInvoke(target.Role))
            {
                if (node.TryGetCurrentPattern(InvokePattern.Pattern, out pattern)) ((InvokePattern)pattern).Invoke();
                else if (node.TryGetCurrentPattern(TogglePattern.Pattern, out pattern)) ((TogglePattern)pattern).Toggle();
                else return Error("unsupported");
            }
            else if (op == "scroll" && node.TryGetCurrentPattern(ScrollPattern.Pattern, out pattern) &&
                ((ScrollPattern)pattern).Current.VerticallyScrollable)
            {
                string direction = Get(q, "value");
                if (direction != "up" && direction != "down") return Error("unsupported");
                ((ScrollPattern)pattern).Scroll(ScrollAmount.NoAmount,
                    direction == "down" ? ScrollAmount.LargeIncrement : ScrollAmount.LargeDecrement);
            }
            else if (op == "fill" && target.Role == ControlType.Edit &&
                node.TryGetCurrentPattern(ValuePattern.Pattern, out pattern) && !((ValuePattern)pattern).Current.IsReadOnly)
                ((ValuePattern)pattern).SetValue(Get(q, "value"));
            else return Error("unsupported");
            return new Map();
        }
        catch (ElementNotAvailableException) { return Error("closed"); }
        catch (Exception) { return Error("action_failed"); }
    }
}
