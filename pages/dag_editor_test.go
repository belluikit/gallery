package pages

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dev/drive"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/dag/v2/dagwidget"
)

// dagPage is the DAG editor page in a test window, used the way a person uses it.
// The canvas is reached through its own API.
type dagPage struct {
	t      *testing.T
	w      bellui.Window
	ui     *drive.Window
	canvas *dagwidget.DAGCanvas
}

func newDAGPage(t *testing.T) *dagPage {
	t.Helper()
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	w.Resize(geo.NewSize(1200, 800))
	w.SetContent(DAGEditorPage(w))
	p := &dagPage{t: t, w: w}
	p.ui = must(drive.On(w))(t)
	p.canvas = must(drive.Widget[*dagwidget.DAGCanvas](p.ui))(t)
	return p
}

// must is for calls that have to work.
func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func (p *dagPage) ok(err error) {
	p.t.Helper()
	if err != nil {
		p.t.Fatal(err)
	}
}

func (p *dagPage) click(q drive.Query) {
	p.t.Helper()
	p.ok(p.ui.Click(q))
}

func (p *dagPage) get(q drive.Query) drive.Element {
	p.t.Helper()
	return must(p.ui.Get(q))(p.t)
}

func menuItem(label string) drive.Query { return drive.Query{Role: core.RoleMenuItem, Label: label} }

func (p *dagPage) prop(t *testing.T, nodeID, key string) any {
	t.Helper()
	meta := map[string]any{}
	if err := json.Unmarshal(p.canvas.Graph().Nodes[nodeID].Metadata, &meta); err != nil {
		t.Fatal(err)
	}
	return meta[key]
}

func (p *dagPage) label(nodeID string) string {
	if n := p.canvas.Graph().Nodes[nodeID]; n != nil {
		return n.Label
	}
	return ""
}

// Every node in the sample pipeline has its component in the registry, or
// the panel shows it with no attributes and the palette cannot make one.
func TestDAGRegistryCoversPipeline(t *testing.T) {
	reg := dagRegistry()
	for id, n := range dagPipeline(reg).Nodes {
		comp := reg.Get(n.TypeTag)
		if comp == nil {
			t.Errorf("node %s: type %q is not in the registry", id, n.TypeTag)
			continue
		}
		if len(comp.Properties) == 0 {
			t.Errorf("component %q declares no attributes", comp.ID)
		}
	}
}

func TestDAGDeleteButton(t *testing.T) {
	p := newDAGPage(t)
	del := drive.Button("Delete")
	if !p.get(del).Disabled() {
		t.Fatal("Delete is enabled with nothing selected")
	}

	edges := len(p.canvas.Graph().Edges)
	p.canvas.SelectNode("join")
	p.click(del)
	if p.canvas.Graph().Nodes["join"] != nil {
		t.Fatal("Delete left the selected node")
	}
	if got := len(p.canvas.Graph().Edges); got != edges-5 {
		t.Fatalf("after deleting join: %d edges, want %d", got, edges-5)
	}
	if !p.get(del).Disabled() {
		t.Fatal("Delete is enabled after the selection was deleted")
	}

	p.click(drive.Button("Undo"))
	if p.canvas.Graph().Nodes["join"] == nil || len(p.canvas.Graph().Edges) != edges {
		t.Fatalf("Undo: join back %v, %d edges, want %d", p.canvas.Graph().Nodes["join"] != nil, len(p.canvas.Graph().Edges), edges)
	}
}

func TestDAGDeleteButtonReadOnly(t *testing.T) {
	p := newDAGPage(t)
	del, editable := drive.Button("Delete"), drive.Field("Editable")
	p.canvas.SelectNode("join")
	p.click(editable)
	if !p.get(del).Disabled() {
		t.Fatal("Delete is enabled on a read-only canvas")
	}
	p.canvas.SelectNode("train")
	if !p.get(del).Disabled() {
		t.Fatal("selecting a node re-enabled Delete on a read-only canvas")
	}
	p.click(editable)
	if p.get(del).Disabled() {
		t.Fatal("Delete stayed disabled when editing came back on with a node selected")
	}
}

// The Delete key on a read-only canvas deletes nothing and keeps the node
// selected, so the panel keeps showing it. x/dag v1.2.0 reported a clear it
// did not do and the page emptied its panel; v1.3.0 fixed that
// (belluikit/bellui#638).
func TestDAGDeleteKeyReadOnly(t *testing.T) {
	p := newDAGPage(t)
	p.canvas.SetCapabilities(dagwidget.Capabilities{})
	p.canvas.SelectNode("train")
	p.w.Canvas().Focus(p.canvas)
	p.ui.Press(event.KeyDelete, 0)
	if p.canvas.Graph().Nodes["train"] == nil {
		t.Fatal("a read-only canvas deleted a node")
	}
	if got := p.get(drive.Field("Name")).Value; got != "Train model" {
		t.Fatalf("the panel shows %q after a Delete the canvas refused", got)
	}
}

// openNodeMenu does what a right-click or a long press on a node does: the
// canvas selects the node, then calls the page's menu hook.
func (p *dagPage) openNodeMenu(id string) {
	p.canvas.SelectNode(id)
	p.canvas.OnNodeSecondaryTapped()(id, &event.PointEvent{AbsolutePosition: geo.NewPos(300, 300)})
}

// rename opens the rename dialog of a node and types a name.
func (p *dagPage) rename(id, name string) {
	p.t.Helper()
	p.openNodeMenu(id)
	p.click(menuItem("Rename…"))
	// The dialog's entry has the old name and the focus, with all of it selected.
	p.ui.Press(event.KeyA, event.KeyModifierShortcutDefault)
	p.ok(p.ui.Type(name))
}

func TestDAGNodeMenuDelete(t *testing.T) {
	p := newDAGPage(t)
	p.openNodeMenu("kpis")
	p.click(menuItem("Delete"))
	if p.canvas.Graph().Nodes["kpis"] != nil {
		t.Fatal("menu Delete left the node")
	}
	p.click(drive.Button("Undo"))
	if p.canvas.Graph().Nodes["kpis"] == nil {
		t.Fatal("Undo did not bring the node back")
	}
}

func TestDAGNodeMenuRename(t *testing.T) {
	p := newDAGPage(t)
	p.rename("kpis", "KPIs")
	p.click(drive.Button("Rename"))

	if got := p.label("kpis"); got != "KPIs" {
		t.Fatalf("label %q after rename, want KPIs", got)
	}
	if got := p.get(drive.Field("Name")).Value; got != "KPIs" {
		t.Fatalf("panel Name %q after rename, want KPIs", got)
	}
	p.click(drive.Button("Undo"))
	if got := p.label("kpis"); got != "Aggregate" {
		t.Fatalf("label %q after Undo, want Aggregate", got)
	}
	if got := p.get(drive.Field("Name")).Value; got != "Aggregate" {
		t.Fatalf("panel Name %q after Undo, want Aggregate", got)
	}
}

// Return in the name field renames, as the Rename button does. On a phone the
// keyboard covers the dialog's buttons, so its Done/✓ key is the only confirm
// in reach; it used to close the keyboard and leave the dialog open
// (belluikit/bellui#629, seen on a Pixel 9a).
func TestDAGNodeMenuRenameOnReturn(t *testing.T) {
	p := newDAGPage(t)
	p.rename("kpis", "KPIs")
	p.ui.Press(event.KeyReturn, 0)

	if got := p.label("kpis"); got != "KPIs" {
		t.Fatalf("label %q after Return, want KPIs", got)
	}
	if p.ui.Has(drive.Button("Rename")) {
		t.Fatal("the rename dialog is still open after Return")
	}
	p.click(drive.Button("Undo"))
	if got := p.label("kpis"); got != "Aggregate" {
		t.Fatalf("label %q after Undo, want Aggregate", got)
	}
}

// The status line names the selected node, and follows its name through a
// rename from the menu, an Undo, and typing in the panel's Name field. It
// used to keep the name the node had when it was selected (seen on a Pixel
// 9a, belluikit/bellui#629).
func TestDAGStatusFollowsRename(t *testing.T) {
	p := newDAGPage(t)
	n := p.canvas.Graph().Nodes["kpis"]
	statusFor := func(name string) drive.Query {
		return drive.Text(fmt.Sprintf("%s: %d in, %d out", name, len(n.Inputs), len(n.Outputs)))
	}
	p.rename("kpis", "KPIs")
	p.ui.Press(event.KeyReturn, 0)
	p.get(statusFor("KPIs"))

	p.click(drive.Button("Undo"))
	p.get(statusFor("Aggregate"))

	p.typeInto(drive.Field("Name"), "!")
	p.get(statusFor("Aggregate!"))
}

// typeInto types s after what is in the field.
func (p *dagPage) typeInto(q drive.Query, s string) {
	p.t.Helper()
	p.click(q)
	p.ui.Press(event.KeyEnd, 0)
	p.ok(p.ui.Type(s))
}

func TestDAGMenuGatedByEditable(t *testing.T) {
	p := newDAGPage(t)
	p.canvas.SetCapabilities(dagwidget.Capabilities{})
	p.openNodeMenu("kpis")
	for _, item := range []string{"Delete", "Rename…"} {
		if !p.get(menuItem(item)).Disabled() {
			t.Errorf("the menu offers %s on a read-only canvas", item)
		}
	}
}

func TestDAGPanelRename(t *testing.T) {
	p := newDAGPage(t)
	p.canvas.SelectNode("dash")
	name := drive.Field("Name")
	if got := p.get(name).Value; got != "Dashboard" {
		t.Fatalf("Name field %q, want Dashboard", got)
	}
	p.typeInto(name, " v2")
	if !p.get(name).Focused() {
		t.Errorf("after typing in Name the focus is on %T, not on the panel's field", p.w.Canvas().Focused())
	}
	if got := p.label("dash"); got != "Dashboard v2" {
		t.Fatalf("label %q after typing, want %q", got, "Dashboard v2")
	}
	for range len(" v2") {
		p.click(drive.Button("Undo"))
	}
	if got := p.label("dash"); got != "Dashboard" {
		t.Fatalf("label %q after undoing each keystroke, want Dashboard", got)
	}
	if got := p.get(name).Value; got != "Dashboard" {
		t.Fatalf("panel Name %q after Undo, want Dashboard", got)
	}
}

// Typing an attribute must keep every keystroke, and what the panel shows
// must be what the node holds.
func TestDAGPanelAttributes(t *testing.T) {
	p := newDAGPage(t)
	p.canvas.SelectNode("dash")
	sched, enabled := drive.Field("Schedule"), drive.Field("Enabled")
	if got := p.get(sched).Value; got != "daily at 06:00" {
		t.Fatalf("Schedule field %q, want the default", got)
	}
	p.ok(p.ui.Fill(sched, "hourly"))
	if !p.get(sched).Focused() {
		t.Errorf("after typing in Schedule the focus is on %T, not on the panel's field", p.w.Canvas().Focused())
	}
	if got := p.prop(t, "dash", "schedule"); got != "hourly" {
		t.Fatalf("schedule %q after typing %q", got, "hourly")
	}
	if got := p.get(sched).Value; got != "hourly" {
		t.Fatalf("panel shows %q after typing %q", got, "hourly")
	}

	p.click(enabled)
	if got := p.prop(t, "dash", "enabled"); got != false {
		t.Fatalf("enabled %v after unticking", got)
	}
	p.click(drive.Button("Undo"))
	if got := p.prop(t, "dash", "enabled"); got != true {
		t.Fatalf("enabled %v after Undo", got)
	}
}

// The library side of issue #16: tapping one palette item several times
// fans the nodes out instead of stacking them, and Undo removes each one.
func TestDAGPaletteTapFansOut(t *testing.T) {
	p := newDAGPage(t)
	p.click(drive.Query{Role: core.RoleTab, Label: "Add node"})
	// The nodes it makes have the same name, so look in the palette only.
	sink := drive.Query{Label: "Sink", Under: must(drive.Widget[*dagwidget.Palette](p.ui))(t)}
	before := len(p.canvas.Graph().Nodes)
	for range 3 {
		p.click(sink)
	}
	if got := len(p.canvas.Graph().Nodes); got != before+3 {
		t.Fatalf("%d nodes after three taps, want %d", got, before+3)
	}
	seen := map[[2]float32]string{}
	for id, n := range p.canvas.Graph().Nodes {
		if other, dup := seen[n.Position]; dup {
			t.Fatalf("nodes %s and %s share position %v", id, other, n.Position)
		}
		seen[n.Position] = id
	}
	for range 3 {
		p.click(drive.Button("Undo"))
	}
	if got := len(p.canvas.Graph().Nodes); got != before {
		t.Fatalf("%d nodes after three undos, want %d", got, before)
	}
}

// The panel follows the selection: after one node, another node's fields are
// drawn, not the first one's.
func TestDAGPanelFollowsSelection(t *testing.T) {
	p := newDAGPage(t)
	shows := func(label, want string) {
		t.Helper()
		if got := p.get(drive.Field(label)).Value; got != want {
			t.Fatalf("the panel's %s holds %q, want %q", label, got, want)
		}
	}
	p.canvas.SelectNode("dash")
	shows("Schedule", "daily at 06:00")
	p.canvas.SelectNode("sessions")
	shows("Name", "Sessionize")
	shows("Batch size", "5000")
	p.canvas.SelectGroup("cleaning")
	shows("Label", "Cleaning")
	p.canvas.ClearSelection()
	p.get(drive.Text("Select a node to view properties"))
}

// On a phone the palette and the panel go below the canvas in tabs, the
// canvas keeps most of the screen, and selecting a node brings up its
// properties. Run with -tags mobile.
func TestDAGPhoneLayout(t *testing.T) {
	p := newDAGPage(t)
	if !bellui.CurrentDevice().IsMobile() {
		t.Skip("desktop layout; run with -tags mobile")
	}
	p.w.Resize(geo.NewSize(412, 860)) // a Pixel 9a in dp
	cs := p.canvas.Size()
	if cs.Width < 380 || cs.Height < 300 {
		t.Fatalf("canvas is %v on a 412×860 screen", cs)
	}
	if min := p.w.Content().MinSize(); min.Width > 412 {
		t.Fatalf("page needs %v wide, more than the screen", min.Width)
	}
	p.click(drive.Query{Role: core.RoleTab, Label: "Add node"})
	p.canvas.SelectNode("dash")
	if !p.get(drive.Query{Role: core.RoleTab, Label: "Properties"}).State.Has(core.StateSelected) {
		t.Fatal("selecting a node left the Add node tab up")
	}
}
