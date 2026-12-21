package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Screens and widgets must use the same inputs that Frame.Step can replay.
// A direct device query would make it possible to ship a mouse-only control.
func TestDeviceReadsStayInInputAdapter(t *testing.T) {
	const engine = "github.com/hajimehoshi/ebiten/v2"
	files := token.NewFileSet()
	for _, dir := range []string{".", "../screens", "../ui", "../.."} {
		paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			if path == "input.go" || strings.HasSuffix(path, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range file.Imports {
				pkg, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if pkg == engine+"/inpututil" {
					t.Errorf("%s reads input outside input.go", path)
				}
				if pkg != engine {
					continue
				}
				name := "ebiten"
				if imp.Name != nil {
					name = imp.Name.Name
				}
				if name == "." {
					t.Errorf("%s hides direct device reads with a dot import", path)
				}
				ast.Inspect(file, func(n ast.Node) bool {
					sel, ok := n.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					obj, ok := sel.X.(*ast.Ident)
					if !ok || obj.Name != name {
						return true
					}
					switch sel.Sel.Name {
					case "CursorPosition", "Wheel", "IsMouseButtonPressed", "IsKeyPressed", "AppendPressedKeys", "AppendInputChars",
						"TouchPosition", "AppendTouchIDs", "AppendGamepadIDs", "IsGamepadButtonPressed", "IsStandardGamepadButtonPressed",
						"GamepadAxisValue", "StandardGamepadAxisValue", "StandardGamepadButtonValue", "GamepadName", "GamepadSDLID", "IsStandardGamepadLayoutAvailable":
						t.Errorf("%s: route %s through internal/game/input.go", files.Position(sel.Pos()), sel.Sel.Name)
					}
					return true
				})
			}
		}
	}
}
