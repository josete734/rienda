using System;
using System.Collections.Generic;
using System.Diagnostics;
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
    private bool limited;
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
        int self = Process.GetCurrentProcess().Id;
        foreach (AutomationElement element in all)
        {
            if (clock.ElapsedMilliseconds > 5200 || list.Count >= 80) break;
            try
            {
                var info = element.Current;
                if (info.IsOffscreen || info.ProcessId <= 0 || info.ProcessId == self ||
                    info.NativeWindowHandle == 0 || !info.IsEnabled) continue;
                string title = Text(info.Name, 160);
                if (String.IsNullOrWhiteSpace(title)) continue;
                string name;
                using (var app = Process.GetProcessById(info.ProcessId)) name = app.ProcessName + ".exe";
                string id = Guid.NewGuid().ToString("N");
                foreach (var old in windows)
                {
                    if (old.Value.Pid == info.ProcessId && old.Value.Title == title &&
                        Automation.Compare(element, old.Value.Window)) { id = old.Key; break; }
                }
                next[id] = new Root { Window = element, Pid = info.ProcessId, Title = title };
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
        if (depth > 25) return;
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
            bool press = state.IsEnabled && CanInvoke(role) &&
                (node.TryGetCurrentPattern(InvokePattern.Pattern, out pattern) ||
                 node.TryGetCurrentPattern(TogglePattern.Pattern, out pattern));
            bool edit = false;
            if ((role == ControlType.Edit || role == ControlType.Document) &&
                node.TryGetCurrentPattern(ValuePattern.Pattern, out pattern))
            {
                var field = (ValuePattern)pattern;
                value = Text(field.Current.Value, 500);
                edit = role == ControlType.Edit && state.IsEnabled && !field.Current.IsReadOnly;
            }
            else if (role == ControlType.Document && node.TryGetCurrentPattern(TextPattern.Pattern, out pattern))
                value = Text(((TextPattern)pattern).DocumentRange.GetText(500), 500);
            if (label.Length != 0 || value.Length != 0 || press || edit)
            {
                string key = (controls.Count + 1).ToString();
                if (press || edit)
                    controls[key] = new Target { Node = node, Window = id, Label = label, Role = role };
                output.Add(new Map { { "ref", key }, { "role", role.ProgrammaticName.Replace("ControlType.", "") },
                    { "name", label }, { "value", value }, { "press", press }, { "edit", edit } });
            }
        }
        if (limited) return;
        int n = 0;
        for (var child = walker.GetFirstChild(node); child != null; child = walker.GetNextSibling(child))
        {
            if (++n > 150) { limited = true; break; }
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
            if (op == "read")
            {
                var output = new List<Map>();
                controls.Clear();
                limited = false;
                visited = 0;
                Walk(root.Window, id, output, 0);
                return new Map { { "controls", output }, { "truncated", limited } };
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
