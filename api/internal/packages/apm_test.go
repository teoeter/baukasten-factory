package packages

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// What apm 0.27.0 printed for `apm marketplace list` on 2026-12-21.
const listed = `[!] A new version of APM is available: 1.0.0 (current: 0.27.0)
Run apm self-update to upgrade

                           Registered Marketplaces
┏━━━━━━━━━━━┳━━━━━━━━━━━━━━━━━━━━━━┳━━━━━━┳━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
┃ Name      ┃ Source               ┃ Ref  ┃ Path                            ┃
┡━━━━━━━━━━━╇━━━━━━━━━━━━━━━━━━━━━━╇━━━━━━╇━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┩
│ baukasten │ /srv/marketplaces/bk │ main │ .claude-plugin/marketplace.json │
│ acme      │ acme/factory-pkgs    │ main │ .claude-plugin/marketplace.json │
└───────────┴──────────────────────┴──────┴─────────────────────────────────┘
[i] Use 'apm marketplace browse <name>' to see plugins
`

// What it printed for `apm marketplace browse baukasten`.
const browsed = `[>] Fetching plugins from 'baukasten'...

                    Plugins in 'baukasten'
┏━━━━━━━━━━━━━┳━━━━━━━━━━━━━┳━━━━━━━━━┳━━━━━━━━━━━━━━━━━━━━━━━┓
┃ Plugin      ┃ Description ┃ Version ┃ Install               ┃
┡━━━━━━━━━━━━━╇━━━━━━━━━━━━━╇━━━━━━━━━╇━━━━━━━━━━━━━━━━━━━━━━━┩
│ go-security │ security    │  0.1.0  │ go-security@baukasten │
│ sign-off    │ Asks a      │  0.1.0  │ sign-off@baukasten    │
│             │ person      │         │                       │
└─────────────┴─────────────┴─────────┴───────────────────────┘
[i] Install a plugin: apm install <plugin-name>@baukasten
`

func TestReadTableReadsTheRowsOfWhatApmPrints(t *testing.T) {
	rows := readTable(listed)
	names, err := rows.column("apm marketplace list", "Name")
	if err != nil || !slices.Equal(names, []string{"baukasten", "acme"}) {
		t.Errorf("the names are %v, %v", names, err)
	}
	sources, _ := rows.column("apm marketplace list", "Source")
	if !slices.Equal(sources, []string{"/srv/marketplaces/bk", "acme/factory-pkgs"}) {
		t.Errorf("the sources are %v", sources)
	}

	// A cell that did not fit goes on in the next row.
	rows = readTable(browsed)
	descriptions, _ := rows.column("apm marketplace browse baukasten", "Description")
	if !slices.Equal(descriptions, []string{"security", "Asks a person"}) {
		t.Errorf("the descriptions are %v", descriptions)
	}
	versions, _ := rows.column("apm marketplace browse baukasten", "Version")
	if !slices.Equal(versions, []string{"0.1.0", "0.1.0"}) {
		t.Errorf("the versions are %v", versions)
	}

	if rows := readTable("[i] No marketplaces registered. Use 'apm marketplace add SOURCE' to register one\n"); len(rows) != 0 {
		t.Errorf("text without a table gave %v", rows)
	}
}

func TestATableWithoutTheColumnIsAnErrorThatNamesTheCommand(t *testing.T) {
	_, err := readTable(browsed).column("apm marketplace browse baukasten", "Name")
	var tool *ToolError
	if !errors.As(err, &tool) || !strings.Contains(tool.Message, "`apm marketplace browse baukasten`") || !strings.Contains(tool.Message, `no column "Name"`) {
		t.Errorf("the error is %v, want a ToolError that names the command and the column", err)
	}
}

func TestSaidGivesTheErrorsOfApmAndWarningsItsWarnings(t *testing.T) {
	failed := "[*] Validating 1 package...\n[x] nothing@baukasten -- Plugin 'nothing' not found in marketplace 'baukasten'.\nAll packages failed validation. Nothing to install.\n"
	if got := said(failed); got != "nothing@baukasten -- Plugin 'nothing' not found in marketplace 'baukasten'." {
		t.Errorf("said gives %q", got)
	}
	if got := said("it broke\n  badly\n"); got != "it broke badly" {
		t.Errorf("said gives %q for output without a mark", got)
	}
	removed := "[!] A new version of APM is available: 1.0.0 (current: 0.27.0)\n[i] Removed _local/go-security from apm_modules/\n[!] Integration cleanup failed: ValueError: Cannot validate surviving package\n[*] Uninstall complete\n"
	if got := warnings(removed); !slices.Equal(got, []string{"Integration cleanup failed: ValueError: Cannot validate surviving package"}) {
		t.Errorf("the warnings are %v", got)
	}
}
