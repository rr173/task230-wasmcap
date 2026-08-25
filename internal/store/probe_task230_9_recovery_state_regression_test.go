package store

import (
	"context"
	"testing"
	"task230-wasmcap/internal/model"
)

func TestRecoveryClearsInterruptedAnalysisAndRestoresRetryableModule(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer st.Close()
	m, err := st.CreateModule(context.Background(), "recover", "digest", `{"functions":[{"name":"main","entry":true}]}`)
	if err != nil { t.Fatal(err) }
	if err = st.SetModuleStatus(context.Background(), m.ID, model.ModuleAnalyzed); err != nil { t.Fatal(err) }
	a, err := st.CreateAnalysis(context.Background(), m.ID, 1)
	if err != nil { t.Fatal(err) }
	if err = st.MarkAnalysisRunning(context.Background(), a.ID); err != nil { t.Fatal(err) }
	if err = st.SetModuleStatus(context.Background(), m.ID, model.ModuleViolating); err != nil { t.Fatal(err) }
	if err = st.Recover(context.Background()); err != nil { t.Fatal(err) }
	got, err := st.GetAnalysis(context.Background(), a.ID)
	if err != nil { t.Fatal(err) }
	if got.Status != model.AnalysisFailed { t.Fatalf("analysis status=%s", got.Status) }
	mod, err := st.GetModule(context.Background(), m.ID)
	if err != nil { t.Fatal(err) }
	if !model.CanAnalyze(mod.Status) { t.Fatalf("module cannot retry after recovery: %s", mod.Status) }
}
