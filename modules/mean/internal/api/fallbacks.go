package api

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/modules/mean/internal/models"
)

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// LookupWiktionary fetches definitions from the free, keyless Wiktionary REST API.
func LookupWiktionary(word string) (*models.Word, error) {
	encoded := url.PathEscape(strings.ToLower(strings.TrimSpace(word)))
	reqURL := "https://en.wiktionary.org/api/rest_v1/page/definition/" + encoded

	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "TheSecretJuice-mean/2.0 (terminal dictionary)")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("wiktionary network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wiktionary HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed map[string][]struct {
		PartOfSpeech string `json:"partOfSpeech"`
		Definitions  []struct {
			Definition string   `json:"definition"`
			Examples   []string `json:"examples"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("wiktionary parse error: %w", err)
	}

	sections, ok := parsed["en"]
	if !ok || len(sections) == 0 {
		return nil, fmt.Errorf("wiktionary has no English entry for %q", word)
	}

	w := &models.Word{
		Word:     strings.TrimSpace(word),
		Source:   "wiktionary",
		CachedAt: time.Now(),
	}
	for _, sec := range sections {
		pos := strings.ToLower(strings.TrimSpace(sec.PartOfSpeech))
		for _, d := range sec.Definitions {
			defText := stripHTML(d.Definition)
			if defText == "" {
				continue
			}
			ex := ""
			if len(d.Examples) > 0 {
				ex = stripHTML(d.Examples[0])
				if len(w.Examples) < 5 {
					w.Examples = append(w.Examples, ex)
				}
			}
			w.Definitions = append(w.Definitions, models.Definition{
				PartOfSpeech: pos,
				Meaning:      defText,
				Example:      ex,
			})
		}
	}
	if len(w.Definitions) == 0 {
		return nil, fmt.Errorf("wiktionary returned empty definitions for %q", word)
	}
	return w, nil
}

// LookupDatamuseDefinitions uses Datamuse's md=dpr metadata endpoint as a free fallback dictionary.
func LookupDatamuseDefinitions(word string) (*models.Word, error) {
	q := strings.ToLower(strings.TrimSpace(word))
	params := url.Values{}
	params.Set("sp", q)
	params.Set("md", "dpr")
	params.Set("max", "3")

	reqURL := datamuseBaseURL + "?" + params.Encode()
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("datamuse def network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("datamuse def HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var items []struct {
		Word string   `json:"word"`
		Defs []string `json:"defs"`
		Tags []string `json:"tags"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}

	for _, it := range items {
		if strings.ToLower(it.Word) != q || len(it.Defs) == 0 {
			continue
		}
		w := &models.Word{
			Word:     it.Word,
			Source:   "datamuse",
			CachedAt: time.Now(),
		}
		for _, tag := range it.Tags {
			if strings.HasPrefix(tag, "pron:") {
				w.Pronunciation = strings.TrimSpace(strings.TrimPrefix(tag, "pron:"))
				break
			}
		}
		for _, raw := range it.Defs {
			parts := strings.SplitN(raw, "\t", 2)
			if len(parts) == 2 {
				pos := expandDatamusePOS(parts[0])
				meaning := strings.TrimSpace(parts[1])
				if meaning != "" {
					w.Definitions = append(w.Definitions, models.Definition{
						PartOfSpeech: pos,
						Meaning:      meaning,
					})
				}
			}
		}
		if len(w.Definitions) > 0 {
			return w, nil
		}
	}
	return nil, fmt.Errorf("datamuse has no definitions for %q", word)
}

func expandDatamusePOS(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "n":
		return "noun"
	case "v":
		return "verb"
	case "adj":
		return "adjective"
	case "adv":
		return "adverb"
	default:
		return code
	}
}

func stripHTML(s string) string {
	cleaned := htmlTagRe.ReplaceAllString(s, "")
	cleaned = html.UnescapeString(cleaned)
	return strings.Join(strings.Fields(cleaned), " ")
}

// OfflineSeed provides a lean built-in fallback dictionary so mean works 100% offline out of the box.
var OfflineSeed = map[string]models.Word{
	"serendipity": {Word: "serendipity", Pronunciation: "/ˌsɛr.ənˈdɪp.ɪ.ti/", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "The occurrence of finding valuable or agreeable things by chance.", Example: "Meeting my mentor on that delayed flight was pure serendipity."}}, Synonyms: []string{"chance", "fortuity", "luck"}, Antonyms: []string{"misfortune"}, Etymology: "Coined by Horace Walpole in 1754 from the fairy tale The Three Princes of Serendip.", Source: "offline-seed"},
	"ephemeral":   {Word: "ephemeral", Pronunciation: "/ɪˈfɛm.ər.əl/", Definitions: []models.Definition{{PartOfSpeech: "adjective", Meaning: "Lasting for a very short time.", Example: "Terminal caches are often ephemeral by design."}}, Synonyms: []string{"fleeting", "transient", "brief"}, Antonyms: []string{"permanent", "enduring"}, Etymology: "From Greek ephemeros, lasting only a day.", Source: "offline-seed"},
	"ubiquitous":  {Word: "ubiquitous", Pronunciation: "/juːˈbɪk.wɪ.təs/", Definitions: []models.Definition{{PartOfSpeech: "adjective", Meaning: "Present, appearing, or found everywhere."}}, Synonyms: []string{"omnipresent", "pervasive"}, Antonyms: []string{"rare", "scarce"}, Etymology: "From Latin ubique, everywhere.", Source: "offline-seed"},
	"pragmatic":   {Word: "pragmatic", Pronunciation: "/præɡˈmæt.ɪk/", Definitions: []models.Definition{{PartOfSpeech: "adjective", Meaning: "Dealing with things sensibly and realistically in a way based on practical considerations."}}, Synonyms: []string{"practical", "realistic"}, Antonyms: []string{"idealistic"}, Source: "offline-seed"},
	"resilient":   {Word: "resilient", Pronunciation: "/rɪˈzɪl.jənt/", Definitions: []models.Definition{{PartOfSpeech: "adjective", Meaning: "Able to withstand or recover quickly from difficult conditions."}}, Synonyms: []string{"tough", "adaptable", "robust"}, Antonyms: []string{"fragile"}, Source: "offline-seed"},
	"idempotent":  {Word: "idempotent", Pronunciation: "/ˌaɪ.dɛmˈpoʊ.tənt/", Definitions: []models.Definition{{PartOfSpeech: "adjective", Meaning: "Denoting an operation that produces the same result whether applied once or multiple times."}}, Synonyms: []string{"repeatable"}, Source: "offline-seed"},
	"heuristics":  {Word: "heuristics", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "Practical rules or approaches used to find satisfactory solutions quickly."}}, Source: "offline-seed"},
	"heuristic":   {Word: "heuristic", Definitions: []models.Definition{{PartOfSpeech: "adjective", Meaning: "Enabling discovery or problem-solving through experience and practical rules."}}, Synonyms: []string{"exploratory", "empirical"}, Source: "offline-seed"},
	"telemetry":   {Word: "telemetry", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "Automated collection and transmission of measurements and runtime diagnostics."}}, Source: "offline-seed"},
	"latency":     {Word: "latency", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "The delay before a transfer of data or execution response begins."}}, Synonyms: []string{"delay", "lag"}, Antonyms: []string{"immediacy"}, Source: "offline-seed"},
	"mitigation":  {Word: "mitigation", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "The action of reducing the severity, seriousness, or risk of something."}}, Synonyms: []string{"reduction", "alleviation"}, Source: "offline-seed"},
	"forensics":   {Word: "forensics", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "Scientific methods and techniques used to investigate incidents, binaries, or evidence."}}, Source: "offline-seed"},
	"entropy":     {Word: "entropy", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "A measure of randomness or uncertainty in data; high entropy often indicates compression or encryption."}}, Source: "offline-seed"},
	"polyglot":    {Word: "polyglot", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "In security, a single file crafted to be valid under multiple distinct file formats simultaneously."}}, Source: "offline-seed"},
	"paradox":     {Word: "paradox", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "A seemingly absurd or self-contradictory statement that may nonetheless prove true."}}, Synonyms: []string{"contradiction", "enigma"}, Source: "offline-seed"},
	"recursion":   {Word: "recursion", Definitions: []models.Definition{{PartOfSpeech: "noun", Meaning: "The process in which a function or structure calls or defines itself."}}, Source: "offline-seed"},
}

// LookupOfflineSeed checks the built-in lean offline dictionary.
func LookupOfflineSeed(word string) (*models.Word, bool) {
	w, ok := OfflineSeed[strings.ToLower(strings.TrimSpace(word))]
	if !ok {
		return nil, false
	}
	copyW := w
	copyW.CachedAt = time.Now()
	return &copyW, true
}
