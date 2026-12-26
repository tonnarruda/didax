package literacy

import (
	"math"
	"testing"
	"time"
)

func rec(id, student string, day int, text string, grade Grade, difficulty string, wcpm float64) ReadingRecord {
	return ReadingRecord{AttemptID: id, StudentID: student, StudentName: student, ReadAt: time.Date(2026, 3, day, 12, 0, 0, 0, time.UTC), TextID: text, TextGrade: grade,
		Difficulty: difficulty, Kind: ReadingSimple, Metrics: ReadingMetrics{WCPM: wcpm, Accuracy: wcpm / 100, Prosody: ProsodyEstimate{Label: "media"}}}
}

func TestCompareReadings(t *testing.T) {
	a := rec("1", "ana", 1, "t1", "EF3", "facil", 50)
	for name, c := range map[string]struct {
		others      []ReadingRecord
		first, last string
		why         NoComparison
	}{
		"uma leitura":                      {nil, "", "", OnlyOneReading},
		"mesma série e dificuldade":        {[]ReadingRecord{rec("2", "ana", 9, "t2", "EF3", "facil", 60)}, "1", "2", ""},
		"dificuldade diferente":            {[]ReadingRecord{rec("2", "ana", 9, "t2", "EF3", "dificil", 40)}, "", "", OtherTexts},
		"série diferente":                  {[]ReadingRecord{rec("2", "ana", 9, "t2", "EF4", "facil", 40)}, "", "", OtherTexts},
		"dificuldade não informada":        {[]ReadingRecord{rec("2", "ana", 9, "t2", "EF3", "", 40), rec("3", "ana", 10, "t3", "EF3", "", 41)}, "", "", OtherTexts},
		"não informada, mas o mesmo texto": {[]ReadingRecord{rec("2", "ana", 9, "t2", "EF3", "", 40), rec("3", "ana", 10, "t2", "EF3", "", 41)}, "2", "3", ""},
		"o do meio não atrapalha":          {[]ReadingRecord{rec("3", "ana", 20, "t3", "EF3", "facil", 70), rec("2", "ana", 9, "t2", "EF3", "dificil", 40)}, "1", "3", ""},
		"vale o grupo de maior período":    {[]ReadingRecord{rec("2", "ana", 3, "t2", "EF3", "facil", 55), rec("3", "ana", 4, "t3", "EF3", "dificil", 40), rec("4", "ana", 20, "t4", "EF3", "dificil", 45)}, "3", "4", ""},
	} {
		got, why := CompareReadings(append(c.others, a))
		if why != c.why || (got == nil) != (c.first == "") {
			t.Errorf("%s = %+v %q", name, got, why)
			continue
		}
		if got != nil && (got.First.AttemptID != c.first || got.Last.AttemptID != c.last) {
			t.Errorf("%s: %s → %s, quer %s → %s", name, got.First.AttemptID, got.Last.AttemptID, c.first, c.last)
		}
	}
	timed := rec("2", "ana", 9, "t1", "EF3", "facil", 60)
	timed.Kind = ReadingTest
	if _, why := CompareReadings([]ReadingRecord{a, timed}); why != OtherTexts {
		t.Error("teste cronometrado comparado com leitura comum")
	}
	newer := rec("2", "ana", 9, "t1", "EF3", "facil", 60)
	newer.Rule = "3"
	if c, _ := CompareReadings([]ReadingRecord{a, newer}); !c.SameText || !c.OtherRule {
		t.Errorf("avisos = %+v", c)
	}
}

func TestSummarizeReadings(t *testing.T) {
	up := rec("4", "ana", 20, "t2", "EF3", "facil", 80)
	up.Metrics.Prosody.Label = "boa"
	groups := GroupByStudent([]ReadingRecord{up, rec("1", "ana", 1, "t1", "EF3", "facil", 50), rec("2", "ana", 5, "t1", "EF3", "facil", 55), rec("3", "Beto", 2, "t1", "EF3", "facil", 40)})
	if len(groups) != 2 || groups[0].Name != "ana" || groups[1].Why != OnlyOneReading {
		t.Fatalf("grupos = %+v", groups)
	}
	s := SummarizeReadings(groups)
	if s.Students != 2 || s.Readings != 4 || s.WCPM != 60 || s.Compared != 1 || s.WCPMChange != 30 || math.Abs(s.AccuracyChange-0.3) > 1e-9 || s.ProsodyUp != 1 || s.Prosody["boa"] != 1 {
		t.Fatalf("consolidado = %+v", s)
	}
	if e := SummarizeReadings(nil); e.WCPM != 0 || e.Compared != 0 {
		t.Fatalf("vazio = %+v", e)
	}
}

func TestReadingRecordOnlyPublished(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	at := &ReadingAttempt{Status: ReadingPublished, PublishedAt: &now, Parts: []ReadingPartResult{{Part: PartText, Metrics: &ReadingMetrics{}}}}
	if _, ok := NewReadingRecord(at, &ReadingActivity{}); !ok {
		t.Fatal("aprovada ficou de fora")
	}
	for _, st := range []ReadingAttemptStatus{ReadingCompleted, ReadingRejected, ReadingSubmitted} {
		at.Status = st
		if _, ok := NewReadingRecord(at, &ReadingActivity{}); ok {
			t.Errorf("%s entrou no relatório", st)
		}
	}
}
