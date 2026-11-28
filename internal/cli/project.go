package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/eusener/kanivet-cli/internal/app"
	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/project"
)

// ExitProjectMissing é o código do `project --check` quando falta alguma versão.
const ExitProjectMissing = 3

func projectCmd(e *Env) *cobra.Command {
	var r runFlags
	var pin, check, asJSON bool
	cmd := &cobra.Command{
		Use:   "project [dir]",
		Short: i18n.T("cli.project"),
		Long:  i18n.T("cli.project_long"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := ""
			if len(args) == 1 {
				dir = args[0]
			}
			if !check && !asJSON {
				if err := e.checkInteractive(r); err != nil {
					return err
				}
			}
			s, err := e.open()
			if err != nil {
				return err
			}
			ctx := context.Background()
			rep, err := s.Project(ctx, dir)
			if errors.Is(err, app.ErrNoDir) {
				return exit(1, i18n.T("err.no_project_dir", err.Error()))
			}
			if err != nil {
				return err
			}
			pins := map[string]bool{}
			if pin {
				pins = app.PinAll(rep)
			}
			switch {
			case asJSON:
				pl, err := s.ProjectPlan(ctx, rep, pins)
				if err != nil {
					return exit(1, err.Error())
				}
				enc := json.NewEncoder(e.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(struct {
					Report *project.Report `json:"report"`
					Plan   *plan.Plan      `json:"plan"`
				}{rep, pl})
			case check:
				printProjectReport(e.Stdout, rep)
				if hasPinnableInstalled(rep) {
					fmt.Fprintln(e.Stdout, i18n.T("project.hint_pin"))
				}
				if app.Missing(rep) > 0 {
					return exit(ExitProjectMissing, "")
				}
				return nil
			}

			if len(rep.Reqs) == 0 {
				printProjectReport(e.Stdout, rep)
				return nil
			}
			// Resolve antes de mostrar: o relatório já diz a versão a instalar e os erros.
			s.ResolveProject(ctx, rep)
			printProjectReport(e.Stdout, rep)
			sel := s.ProjectSelection(rep, pins)
			if len(sel.Reqs) == 0 {
				fmt.Fprintln(e.Stdout, i18n.T("project.nothing"))
				if hasPinnableInstalled(rep) {
					fmt.Fprintln(e.Stdout, i18n.T("project.hint_pin"))
				}
				return nil
			}
			fmt.Fprintln(e.Stdout)
			err = e.applyWith(s, r, func(s *app.Session) (*plan.Plan, error) {
				return s.ProjectPlan(ctx, rep, pins)
			}, "", false)
			if err != nil || r.dryRun {
				return err
			}
			for _, h := range app.ProjectHints(rep, pins) {
				fmt.Fprintln(e.Stdout, h)
			}
			return nil
		},
	}
	r.bind(cmd)
	cmd.Flags().BoolVar(&pin, "pin", false, i18n.T("flag.pin"))
	cmd.Flags().BoolVar(&check, "check", false, i18n.T("flag.check"))
	cmd.Flags().BoolVar(&asJSON, "json", false, i18n.T("flag.project_json"))
	return cmd
}

func hasPinnableInstalled(rep *project.Report) bool {
	for _, q := range rep.Reqs {
		if q.State == project.StateInstalled && q.Pinnable {
			return true
		}
	}
	return false
}

// printProjectReport imprime os requisitos, os conflitos, os não gerenciados e os avisos.
func printProjectReport(w io.Writer, rep *project.Report) {
	if rep.Empty() {
		fmt.Fprintln(w, i18n.T("project.none", rep.Dir))
		return
	}
	fmt.Fprintln(w, i18n.T("project.title", rep.Dir))
	if len(rep.Reqs) > 0 {
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, q := range rep.Reqs {
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", q.Item, q.Spec, app.ReqSource(q.Source, q.Path), app.ReqState(q))
		}
		tw.Flush()
	}
	section := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		fmt.Fprintln(w, title)
		for _, l := range lines {
			fmt.Fprintln(w, "  "+l)
		}
	}
	var conflicts, unmanaged, warnings []string
	for _, c := range rep.Conflicts {
		conflicts = append(conflicts, app.ConflictText(c))
	}
	for _, u := range rep.Unmanaged {
		unmanaged = append(unmanaged, app.UnmanagedText(u))
	}
	for _, wn := range rep.Warnings {
		warnings = append(warnings, app.WarningText(wn))
	}
	section(i18n.T("project.conflicts"), conflicts)
	section(i18n.T("project.unmanaged"), unmanaged)
	section(i18n.T("project.warnings"), warnings)
}
