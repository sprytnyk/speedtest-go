package results

import (
	"bytes"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/librespeed/speedtest-go/database/schema"
)

var captureDir = flag.String("capture-dir", "", "directory for screenshot inputs")
var captureVersion = flag.String("capture-version", "", "release label")

func TestCapturePages(t *testing.T) {
	save := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(*captureDir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}

	page := StatsData{LoggedIn: true, BaseURL: "/", ListURL: "/stats/", Version: *captureVersion}
	page.ReleaseURL = "https://github.com/sprytnyk/speedtest-go/releases/tag/" + *captureVersion
	start := time.Date(2026, 12, 21, 16, 42, 0, 0, time.UTC)
	for i, speeds := range [][4]string{
		{"842.36", "386.24", "8.42", "0.68"},
		{"824.91", "381.58", "9.10", "1.22"},
		{"476.23", "214.72", "14.36", "2.14"},
		{"836.05", "392.14", "8.23", "0.72"},
		{"781.57", "349.22", "10.52", "1.07"},
		{"460.14", "206.88", "15.33", "2.55"},
		{"853.24", "397.06", "8.61", "0.54"},
		{"839.50", "374.46", "9.14", "0.82"},
	} {
		record := schema.TelemetryData{
			Timestamp: start.Add(-time.Duration(i*47) * time.Minute),
			UUID:      fmt.Sprintf("01K4H9ZX7C8T2M5WQ3BN6D%04d", 4837-i*313),
			IPAddress: "192.0.2.10",
			ISPInfo:   `{"processedString":"192.0.2.10 - Example Fiber, Ukraine","rawIspInfo":{"city":"Kyiv","country":"Ukraine","iso_code":"UA"}}`,
			Language:  "en,uk;q=0.9",
			UserAgent: "Mozilla/5.0 (X11; Linux x86_64) Gecko/20100101 Firefox/145.0",
			Download:  speeds[0], Upload: speeds[1], Ping: speeds[2], Jitter: speeds[3],
		}
		if i == 0 {
			record.Extra = `{"server":"Kyiv","latency":{
				"idle":{"avg":8.42,"low":7.51,"high":10.61,"jitter":0.68},
				"download":{"avg":17.63,"low":12.40,"high":24.81,"jitter":2.14},
				"upload":{"avg":25.18,"low":18.32,"high":38.15,"jitter":3.26}}}`
			record.Log = "1766334000000: Test started\n1766334002400: Download started\n1766334018400: Upload started\n1766334034200: Test complete"
		}
		page.Data = append(page.Data, newStatsEntry(record))
	}

	render := func(name string) {
		t.Helper()
		var html bytes.Buffer
		if err := statsTemplate.Execute(&html, &page); err != nil {
			t.Fatal(err)
		}
		save(name, html.Bytes())
	}
	render("stats-list.html")
	page.Single = true
	page.Data = page.Data[:1]
	page.Query = page.Data[0].UUID
	render("stats-detail.html")

	initFonts()
	var image bytes.Buffer
	first := page.Data[0]
	if err := png.Encode(&image, renderResult(&first.TelemetryData, first.ISP, imageTexts["en"], &darkResultPalette)); err != nil {
		t.Fatal(err)
	}
	save("result.png", image.Bytes())
}
