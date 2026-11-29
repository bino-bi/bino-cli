//go:build integration

package cli

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"bino.bi/bino/internal/pdf"
	"bino.bi/bino/internal/schema"
)

// Values that must never reach the fact sheet.
const (
	fsSecretDir   = "d7f3secretdir"
	fsConnSecret  = "hunter2-conn-secret"
	fsConstSecret = "hunter2-const"
)

// factSheetProject is a small project with every kind of secret the fact
// sheet must keep out: a ${VAR} in a DataSource path, an inline
// ConnectionSecret, an inline SigningProfile key and a password-like
// constant. It also has a component behind a false constraint and a page
// whose format does not match the artefact.
func factSheetProject(t *testing.T) map[string]string {
	t.Helper()
	certPEM, keyPEM := factSheetKeyPair(t)
	indent := func(s string) string { return "      " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n      ") }
	return map[string]string{
		"bino.toml":                "report-id = \"factsheet-test\"\n\n[hooks]\npost-build = [\"ls \\\"$BINO_OUTPUT_DIR\\\"/bino-factsheet-*.json > \\\"$BINO_OUTPUT_DIR\\\"/hook-saw.txt 2>/dev/null; true\"]\n",
		fsSecretDir + "/sales.csv": "region,actual,plan\nNorth,1000,900\nSouth,500,600\n",
		"datasources/sales.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSource
metadata:
  name: sales_csv
  labels:
    owner: ${FS_DATA_DIR}
spec:
  type: csv
  path: ../${FS_DATA_DIR}/sales.csv
`,
		"datasets/sales.yaml": `apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: sales_region
  description: Sales by region
spec:
  dependencies: [sales_csv]
  constants:
    dbPassword: ` + fsConstSecret + `
  query: |
    SELECT region AS category, CASE region WHEN 'North' THEN 1 ELSE 2 END AS categoryIndex,
           SUM(actual) AS ac1, SUM(plan) AS pl1
    FROM sales_csv GROUP BY region ORDER BY categoryIndex
`,
		"secrets/conn.yaml": `apiVersion: bino.bi/v1alpha1
kind: ConnectionSecret
metadata:
  name: bucket
spec:
  type: s3
  s3:
    keyId: AKIAFACTSHEET
    secret: ` + fsConnSecret + `
`,
		"signing/signer.yaml": `apiVersion: bino.bi/v1alpha1
kind: SigningProfile
metadata:
  name: signer
spec:
  certificate:
    inline: |
` + indent(certPEM) + `
  privateKey:
    inline: |
` + indent(keyPEM) + `
  signer:
    name: Test Signer
`,
		"pages/sales.yaml": `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: sales
  labels:
    area: finance
spec:
  pageFormat: a4
  pageOrientation: landscape
  titleScenarios: [ac1, pl1]
  children:
    - kind: Table
      metadata:
        name: regions
      spec:
        dataset: sales_region
        type: sum
        order: categoryindex
        scenarios: inherited-page
        variances: [dac1_pl1_pos]
    - kind: Text
      metadata:
        name: previewNote
        constraints: ["mode==preview"]
      spec:
        value: only in preview
---
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: wide
spec:
  pageFormat: xga
  children:
    - kind: Text
      metadata:
        name: wideText
      spec:
        value: wide
`,
		"reports/report.yaml": `apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: report
spec:
  filename: report.pdf
  title: Fact sheet test
  format: a4
  orientation: landscape
  language: en
  signingProfile: signer
  layoutPages: [sales, wide]
`,
	}
}

func factSheetKeyPair(t *testing.T) (certPEM, keyPEM string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(7),
		Subject:               pkix.Name{CommonName: "fact sheet signer"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
}

// runFactSheetBuild builds the project and returns the out dir and the error.
func runFactSheetBuild(t *testing.T, files map[string]string, extraToml string, args ...string) (string, error) {
	t.Helper()
	project := t.TempDir()
	writeFiles(t, project, files)
	if extraToml != "" {
		writeFiles(t, project, map[string]string{"bino.toml": files["bino.toml"] + extraToml})
	}
	outDir := t.TempDir()
	root := newRootCommand()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs(append([]string{"build", "--work-dir", project, "--out-dir", outDir}, args...))
	return outDir, root.ExecuteContext(context.Background())
}

func factSheets(t *testing.T, outDir string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(outDir, "bino-factsheet-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestBuildFactSheet(t *testing.T) {
	requireRenderStack(t)
	t.Setenv("CI", "1")
	t.Setenv("FS_DATA_DIR", fsSecretDir)
	key := "PRIVATE KEY"

	files := factSheetProject(t)
	outDir, err := runFactSheetBuild(t, files, "")
	if err != nil {
		t.Fatal(err)
	}
	sheets := factSheets(t, outDir)
	if len(sheets) != 1 {
		t.Fatalf("fact sheets = %v, want one", sheets)
	}
	data, err := os.ReadFile(sheets[0])
	if err != nil {
		t.Fatal(err)
	}

	t.Run("schema", func(t *testing.T) {
		if err := schema.ValidateFactSheet(data); err != nil {
			t.Fatalf("fact sheet does not validate: %v\n%s", err, data)
		}
	})

	t.Run("no secrets", func(t *testing.T) {
		text := string(data)
		for _, secret := range []string{fsSecretDir, fsConnSecret, fsConstSecret, "AKIAFACTSHEET", key} {
			if strings.Contains(text, secret) {
				t.Errorf("fact sheet contains %q", secret)
			}
		}
		if !strings.Contains(text, "${FS_DATA_DIR}") {
			t.Error("fact sheet does not show the ${FS_DATA_DIR} placeholder")
		}
	})

	var sheet FactSheet
	if err := json.Unmarshal(data, &sheet); err != nil {
		t.Fatal(err)
	}

	t.Run("documents", func(t *testing.T) {
		byName := map[string]fsDocument{}
		for _, d := range sheet.Documents {
			byName[d.Kind+"/"+d.Name] = d
		}
		for _, name := range []string{"ConnectionSecret/bucket", "SigningProfile/signer"} {
			d, ok := byName[name]
			if !ok || hasSpec(d) {
				t.Errorf("%s: listed %v, spec %s; want listed without spec", name, ok, d.Spec)
			}
		}
		ds := byName["DataSet/sales_region"]
		var spec struct {
			Constants map[string]string `json:"constants"`
		}
		if err := json.Unmarshal(ds.Spec, &spec); err != nil || spec.Constants["dbPassword"] != "[REDACTED]" || ds.Description != "Sales by region" {
			t.Errorf("dataset row = %+v (%v)", ds, err)
		}
		if page := byName["LayoutPage/sales"]; !slices.Equal(page.Artefacts, []string{"report"}) || page.Labels["area"] != "finance" {
			t.Errorf("page row = %+v", page)
		}
		if src := sheet.Datasources; len(src) != 1 || src[0].Path != "../${FS_DATA_DIR}/sales.csv" || src[0].Type != "csv" {
			t.Errorf("datasources = %+v", src)
		}
	})

	t.Run("artefact", func(t *testing.T) {
		if len(sheet.Artefacts) != 1 {
			t.Fatalf("artefacts = %+v", sheet.Artefacts)
		}
		a := sheet.Artefacts[0]
		pages, err := pdf.PageCount(filepath.Join(outDir, "report.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		if a.Pages != pages || a.Pages == 0 || a.Bytes == 0 || a.Format != "a4" {
			t.Errorf("artefact = %+v, PDF has %d pages", a, pages)
		}
		if a.Signing == nil || !strings.Contains(a.Signing.CertSubject, "fact sheet signer") || a.Signing.Profile != "signer" {
			t.Errorf("signing = %+v", a.Signing)
		}
	})

	t.Run("components", func(t *testing.T) {
		names := make([]string, 0, len(sheet.Components))
		for _, c := range sheet.Components {
			names = append(names, c.Kind+"/"+c.Name)
		}
		if !slices.Equal(names, []string{"Table/regions"}) {
			t.Fatalf("components = %v, want only the table", names)
		}
		c := sheet.Components[0]
		if !slices.Equal(c.Scenarios, []string{"ac1", "pl1"}) {
			t.Errorf("scenarios = %v, want the page's", c.Scenarios)
		}
		if len(c.Variances) != 1 || c.Variances[0] != (fsVariance{Token: "dac1_pl1_pos", Type: "d", Base: "ac1", Delta: "pl1", Sentiment: "pos"}) {
			t.Errorf("variances = %+v", c.Variances)
		}
		if c.Drawn == nil || len(c.Drawn.Scenarios) == 0 {
			t.Errorf("drawn = %+v, want the engine's view", c.Drawn)
		}
		if len(sheet.SkippedPages) != 1 || sheet.SkippedPages[0] != (fsSkippedPage{Artefact: "report", Name: "wide", Reason: "format_mismatch"}) {
			t.Errorf("skipped = %+v", sheet.SkippedPages)
		}
		if len(sheet.Datasets) != 1 || !slices.Contains(sheet.Datasets[0].Columns, "ac1") || sheet.Datasets[0].RowCount != 2 {
			t.Errorf("datasets = %+v", sheet.Datasets)
		}
	})

	t.Run("hook reads it", func(t *testing.T) {
		saw, err := os.ReadFile(filepath.Join(outDir, "hook-saw.txt"))
		if err != nil || !strings.Contains(string(saw), filepath.Base(sheets[0])) {
			t.Errorf("post-build hook saw %q (%v), want %s", saw, err, filepath.Base(sheets[0]))
		}
	})
}

func TestBuildFactSheetOff(t *testing.T) {
	requireRenderStack(t)
	t.Setenv("CI", "1")
	t.Setenv("FS_DATA_DIR", fsSecretDir)
	files := factSheetProject(t)

	t.Run("flag", func(t *testing.T) {
		outDir, err := runFactSheetBuild(t, files, "", "--no-fact-sheet")
		if err != nil {
			t.Fatal(err)
		}
		if got := factSheets(t, outDir); len(got) != 0 {
			t.Errorf("fact sheets = %v, want none", got)
		}
	})
	t.Run("bino.toml", func(t *testing.T) {
		outDir, err := runFactSheetBuild(t, files, "\n[build.args]\nno-fact-sheet = true\n")
		if err != nil {
			t.Fatal(err)
		}
		if got := factSheets(t, outDir); len(got) != 0 {
			t.Errorf("fact sheets = %v, want none", got)
		}
	})
	t.Run("failed build", func(t *testing.T) {
		broken := map[string]string{}
		for k, v := range files {
			broken[k] = v
		}
		broken["datasets/sales.yaml"] = strings.Replace(files["datasets/sales.yaml"], "FROM sales_csv", "FROM no_such_table", 1)
		outDir, err := runFactSheetBuild(t, broken, "")
		if err == nil {
			t.Fatal("broken build succeeded")
		}
		if got := factSheets(t, outDir); len(got) != 0 {
			t.Errorf("fact sheets = %v, want none", got)
		}
	})
}

func TestBuildFactSheetSizeCap(t *testing.T) {
	requireRenderStack(t)
	t.Setenv("CI", "1")
	t.Setenv("FS_DATA_DIR", fsSecretDir)
	defer func(n int) { factSheetMaxBytes = n }(factSheetMaxBytes)
	factSheetMaxBytes = 1024

	outDir, err := runFactSheetBuild(t, factSheetProject(t), "")
	if err != nil {
		t.Fatal(err)
	}
	sheets := factSheets(t, outDir)
	if len(sheets) != 1 {
		t.Fatalf("fact sheets = %v", sheets)
	}
	data, err := os.ReadFile(sheets[0])
	if err != nil {
		t.Fatal(err)
	}
	var sheet FactSheet
	if err := json.Unmarshal(data, &sheet); err != nil {
		t.Fatal(err)
	}
	if !sheet.SpecsTruncated || len(sheet.Components) == 0 {
		t.Errorf("specs_truncated = %v, components = %d", sheet.SpecsTruncated, len(sheet.Components))
	}
	for _, d := range sheet.Documents {
		if hasSpec(d) {
			t.Errorf("%s/%s kept its spec over the cap", d.Kind, d.Name)
		}
	}
}

func hasSpec(d fsDocument) bool {
	return len(d.Spec) > 0 && string(d.Spec) != "null"
}
