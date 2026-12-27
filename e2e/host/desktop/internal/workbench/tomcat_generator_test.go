package workbench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/1lck/Lithe-IDEA/desktop/internal/core"
	"github.com/1lck/Lithe-IDEA/desktop/internal/projectgen"
)

// Exercise the installed archive with the host's form, planner and file executor.
// Both API versions and all build files must be generated without a network.
func TestTomcatPluginGeneratesServletProjects(t *testing.T) {
	inputs := requireTomcatInputs(t)
	kernel := core.NewClient()
	h := newHarness(t, &testKernel{Client: kernel})
	installed := installOfficialPluginArchive(t, h, inputs.archive, tomcatPluginID)
	manifest, err := os.ReadFile(filepath.Join(installed, "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"jakarta", "javax"} {
		version := map[string]string{"jakarta": "6.0.0", "javax": "4.0.1"}[api]
		for _, recipe := range []struct{ kind, build, settings string }{
			{"maven", "pom.xml", ""},
			{"gradle", "build.gradle", "settings.gradle"},
			{"gradle-kotlin", "build.gradle.kts", "settings.gradle.kts"},
		} {
			t.Run(api+"/"+recipe.kind, func(t *testing.T) {
				home := t.TempDir()
				in := core.ProjectGeneratorFormInput{
					ProjectName: "web-demo",
					Values:      map[string]any{"type": recipe.kind, "api": api, "jdk": home, "groupId": "org.example.demo"},
					Edited:      []string{"type", "groupId", "api"},
					Tools:       map[string][]core.ProjectToolInstallation{"jdk": {{Home: home, Version: "21.0.2"}}},
				}
				plan, err := kernel.ProjectGenerationPlanOf(t.Context(), manifest, "servlet-web", installed, in)
				if err != nil {
					t.Fatal(err)
				}
				if plan.UsesNetwork || len(plan.ToolPins) != 1 || plan.ToolPins[0].Home != home {
					t.Fatalf("unexpected network or JDK selection: %+v", plan)
				}
				out := projectgen.Run(t.Context(), projectgen.Request{Parent: t.TempDir(), Name: in.ProjectName, Plan: plan, Kernel: kernel})
				if out.Failure != nil {
					t.Fatal(out.Failure)
				}
				const source = "src/main/java/org/example/demo/HelloServlet.java"
				if len(out.OpenFiles) != 1 || out.OpenFiles[0] != source {
					t.Fatalf("open files: %v", out.OpenFiles)
				}
				check := func(path, token string) {
					t.Helper()
					data, err := os.ReadFile(filepath.Join(out.Path, path))
					if err != nil || !strings.Contains(string(data), token) {
						t.Fatalf("%s lacks %q: %v", path, token, err)
					}
				}
				check(source, "import "+api+".servlet.http.HttpServlet;")
				check(recipe.build, api+".servlet-api")
				if recipe.kind == "maven" {
					check(recipe.build, "<packaging>war</packaging>")
					check(recipe.build, "<version>"+version+"</version>")
					check(recipe.build, "<scope>provided</scope>")
				} else {
					check(recipe.build, `id("war")`)
					check(recipe.build, `providedCompile("`+api+".servlet:"+api+".servlet-api:"+version+`")`)
					check(recipe.settings, `rootProject.name = "web-demo"`)
				}
				check("src/main/webapp/index.jsp", `href="hello"`)
			})
		}
	}
}
