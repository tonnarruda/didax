package httpapi

import (
	"encoding/csv"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Uso justo de IA no backoffice (SPEC-022 UJ-02, UJ-03).

func (s *Server) registerBackofficeFairUse(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/fair-use", s.operatorCan(operator.PermAIUsageRead, s.boFairUse))
	mux.HandleFunc("GET /v1/backoffice/fair-use.csv", s.operatorCan(operator.PermAIUsageRead, s.boFairUseCSV))
	mux.HandleFunc("PUT /v1/backoffice/fair-use/threshold", s.operatorCan(operator.PermAIUsageWrite, s.boSetFairUseThreshold))
}

type boFairUseFeatureJSON struct {
	Feature      string `json:"feature"`
	Calls        int    `json:"calls"`
	CostMicroUSD int64  `json:"cost_micro_usd"`
}

type boFairUsePersonJSON struct {
	SchoolID     string                 `json:"school_id"`
	SchoolName   string                 `json:"school_name"`
	UserID       string                 `json:"user_id"`
	Name         string                 `json:"name"`
	Role         string                 `json:"role"`
	Calls        int                    `json:"calls"`
	Unpriced     int                    `json:"unpriced"`
	CostMicroUSD int64                  `json:"cost_micro_usd"`
	Over         bool                   `json:"over"`
	Features     []boFairUseFeatureJSON `json:"features"`
}

type boFairUseSchoolJSON struct {
	SchoolID     string `json:"school_id"`
	SchoolName   string `json:"school_name"`
	Calls        int    `json:"calls"`
	CostMicroUSD int64  `json:"cost_micro_usd"`
	People       int    `json:"people"`
	Over         int    `json:"over"`
}

type boFairUseJSON struct {
	Period            string                `json:"period"`
	Current           bool                  `json:"current"`
	Periods           []string              `json:"periods"`
	ThresholdMicroUSD int64                 `json:"threshold_micro_usd"`
	CostMicroUSD      int64                 `json:"cost_micro_usd"`
	Calls             int                   `json:"calls"`
	People            []boFairUsePersonJSON `json:"people"`
	Schools           []boFairUseSchoolJSON `json:"schools"`
}

func toBOFairUse(rep *backoffice.FairUseReport) boFairUseJSON {
	out := boFairUseJSON{
		Period: rep.Period, Current: rep.Current, Periods: rep.Periods, ThresholdMicroUSD: rep.ThresholdMicroUSD,
		CostMicroUSD: rep.CostMicroUSD, Calls: rep.Calls,
		People: make([]boFairUsePersonJSON, 0, len(rep.People)), Schools: make([]boFairUseSchoolJSON, 0, len(rep.Schools)),
	}
	for _, p := range rep.People {
		fs := make([]boFairUseFeatureJSON, 0, len(p.Features))
		for _, f := range p.Features {
			fs = append(fs, boFairUseFeatureJSON{Feature: string(f.Feature), Calls: f.Calls, CostMicroUSD: f.CostMicroUSD})
		}
		out.People = append(out.People, boFairUsePersonJSON{
			SchoolID: p.SchoolID, SchoolName: p.SchoolName, UserID: p.UserID, Name: p.Name, Role: string(p.Role),
			Calls: p.Calls, Unpriced: p.Unpriced, CostMicroUSD: p.CostMicroUSD, Over: p.Over, Features: fs,
		})
	}
	for _, sc := range rep.Schools {
		out.Schools = append(out.Schools, boFairUseSchoolJSON{
			SchoolID: sc.SchoolID, SchoolName: sc.SchoolName, Calls: sc.Calls, CostMicroUSD: sc.CostMicroUSD, People: sc.People, Over: sc.Over,
		})
	}
	return out
}

func (s *Server) boFairUse(w http.ResponseWriter, r *http.Request) {
	rep, err := s.backoffice.FairUse(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toBOFairUse(rep))
}

type boFairUseThresholdRequest struct {
	// ThresholdUSD é o limite em dólares por mês (ex.: 15 ou 15.5).
	ThresholdUSD *float64 `json:"threshold_usd"`
}

func (s *Server) boSetFairUseThreshold(w http.ResponseWriter, r *http.Request) {
	var req boFairUseThresholdRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.ThresholdUSD == nil || math.IsNaN(*req.ThresholdUSD) || math.IsInf(*req.ThresholdUSD, 0) {
		s.writeError(w, r, lessonplan.Invalid("informe o limite em dólares por mês",
			lessonplan.FieldError{Field: "threshold_usd", Reason: "required"}))
		return
	}
	if err := s.backoffice.SetFairUseThreshold(r.Context(), int64(math.Round(*req.ThresholdUSD*1e6))); err != nil {
		s.writeError(w, r, err)
		return
	}
	s.boFairUse(w, r)
}

// usdCSV escreve micro-dólares como "12,3456" (Excel em português).
func usdCSV(micro int64) string {
	return strings.Replace(strconv.FormatFloat(float64(micro)/1e6, 'f', 4, 64), ".", ",", 1)
}

// boFairUseCSV exporta o mês por pessoa e por escola (UJ-03): `;` e BOM,
// como o relatório do quiz ao vivo.
func (s *Server) boFairUseCSV(w http.ResponseWriter, r *http.Request) {
	rep, err := s.backoffice.FairUse(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="uso-de-ia-%s.csv"`, rep.Period))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	_ = cw.Write([]string{"Nível", "Mês", "Escola (ID)", "Escola", "Pessoa (ID)", "Pessoa", "Papel", "Chamadas", "Custo real (US$)", "Acima do limite", "Funcionalidade de maior custo"})
	for _, sc := range rep.Schools {
		_ = cw.Write([]string{"escola", rep.Period, sc.SchoolID, csvSafe(sc.SchoolName), "", "", "",
			strconv.Itoa(sc.Calls), usdCSV(sc.CostMicroUSD), strconv.Itoa(sc.Over), ""})
	}
	for _, p := range rep.People {
		top := ""
		if len(p.Features) > 0 {
			top = string(p.Features[0].Feature)
		}
		_ = cw.Write([]string{"pessoa", rep.Period, p.SchoolID, csvSafe(p.SchoolName), p.UserID, csvSafe(p.Name), string(p.Role),
			strconv.Itoa(p.Calls), usdCSV(p.CostMicroUSD), yesNo(p.Over), top})
	}
	cw.Flush()
}
