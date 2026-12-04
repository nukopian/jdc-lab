package wordcount

import "testing"

// Trained on a few lines of each kind, the classifier places new lines by
// the words they share with each kind's, and the heading's words count too.
func TestPredict(t *testing.T) {
	var m Model
	for _, ex := range []struct{ text, heading, kind string }{
		{"Manage the rota and schedule care visits", "Duties", "responsibilities"},
		{"Carry out planned maintenance on the line", "Duties", "responsibilities"},
		{"Full UK driving licence essential", "About you", "requirements"},
		{"Experience of care coordination required", "About you", "requirements"},
		{"25 days holiday plus bank holidays", "Benefits", "benefits"},
		{"Company pension and free parking", "Benefits", "benefits"},
	} {
		m.Add(ex.text, ex.heading, ex.kind)
	}
	for _, tt := range []struct{ text, heading, want string }{
		{"Schedule the maintenance visits", "", "responsibilities"},
		{"A driving licence is essential", "", "requirements"},
		{"Free parking on site", "", "benefits"},
		{"Plan the week", "Benefits", "benefits"}, // the heading decides it
	} {
		if got := m.Predict(tt.text, tt.heading); got != tt.want {
			t.Errorf("Predict(%q, %q) = %q, want %q", tt.text, tt.heading, got, tt.want)
		}
	}
	var empty Model
	if got := empty.Predict("anything", ""); got != "" {
		t.Errorf("an untrained model predicts %q, want nothing", got)
	}
}
