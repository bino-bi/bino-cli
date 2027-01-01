package schema

import "testing"

// TestValidate_PartialRefOverride verifies that a referenced component child may
// override individual spec fields without re-supplying the referenced spec's
// required fields (Issue 1: base/full split).
func TestValidate_PartialRefOverride(t *testing.T) {
	yaml := `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: Table
      ref: sales_table
      spec:
        filter: "amount > 0"
`
	if err := Validate([]byte(yaml)); err != nil {
		t.Errorf("partial ref override should pass, got: %v", err)
	}
}

// TestValidate_InlineChildRequiresDataset verifies that an inline child (no ref)
// still requires the spec's mandatory fields.
func TestValidate_InlineChildRequiresDataset(t *testing.T) {
	yaml := `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: Table
      spec:
        filter: "amount > 0"
`
	err := Validate([]byte(yaml))
	if err == nil {
		t.Fatal("inline Table child without dataset should fail")
	}
	if !IsValidationError(err) {
		t.Fatalf("expected *ValidationError, got %T", err)
	}
}

// TestValidate_RefOverrideTypoFails verifies that a typo inside an override spec
// is rejected because the referenced base spec is closed (additionalProperties:false).
func TestValidate_RefOverrideTypoFails(t *testing.T) {
	yaml := `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: Table
      ref: sales_table
      spec:
        filterr: "amount > 0"
`
	if err := Validate([]byte(yaml)); err == nil {
		t.Fatal("typo in ref override spec should fail")
	}
}

// TestValidate_TreeNodeRefPartialSpec covers the exact false positive from
// example-reports#86: a tree node (or layout child) referencing a chart
// component may override only individual fields (e.g. filter) without
// re-supplying the referenced spec's required dataset, while inline nodes
// still require it.
func TestValidate_TreeNodeRefPartialSpec(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "tree node ref with filter-only spec accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"category_1"}]'
  nodes:
    - id: category_1
      kind: ChartStructure
      ref: 202_country_chart
      optional: true
      spec:
        filter: rowGroup IN ('europe')
`,
			wantErr: false,
		},
		{
			name: "layout child ref with filter-only spec accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: ChartStructure
      ref: 202_country_chart
      spec:
        filter: rowGroup IN ('europe')
`,
			wantErr: false,
		},
		{
			name: "inline tree node with filter-only spec rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"category_1"}]'
  nodes:
    - id: category_1
      kind: ChartStructure
      spec:
        filter: rowGroup IN ('europe')
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

// TestValidate_Strictness covers the additionalProperties:false cases (Issue 2):
// misspelled spec fields, unknown top-level keys, and unknown keys inside a
// ConnectionSecret are all rejected, while valid documents still pass.
func TestValidate_Strictness(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "ChartStructure spec typo rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartStructure
metadata:
  name: chart
spec:
  dataset: revenue
  scenrios: [ac1]
`,
			wantErr: true,
		},
		{
			name: "unknown top-level key rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
foo: bar
`,
			wantErr: true,
		},
		{
			name: "DataSet derive and assert accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    pp2: { from: ac1, shift: 1 year, grain: month }
  assert:
    pp3: { from: pl1, shift: 2 quarter, grain: week }
`,
			wantErr: false,
		},
		{
			name: "DataSet derive pp5 rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    pp5: { from: ac1, shift: 1 year, grain: month }
`,
			wantErr: true,
		},
		{
			name: "DataSet derive ac1 as key rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    ac1: { from: pp1, shift: 1 year, grain: month }
`,
			wantErr: true,
		},
		{
			name: "DataSet derive shift in words rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    pp1: { from: ac1, shift: one year, grain: month }
`,
			wantErr: true,
		},
		{
			name: "DataSet derive without grain rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    pp1: { from: ac1, shift: 1 year }
`,
			wantErr: true,
		},
		{
			name: "DataSet derive unknown from rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    pp1: { from: revenue, shift: 1 year, grain: month }
`,
			wantErr: true,
		},
		{
			name: "DataSet derive unknown sub-key rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: DataSet
metadata:
  name: ds
spec:
  query: SELECT 1
  derive:
    pp1: { from: ac1, shift: 1 year, grain: month, tolerance: 1 }
`,
			wantErr: true,
		},
		{
			name: "ConnectionSecret s3 valid",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ConnectionSecret
metadata:
  name: my_s3
spec:
  type: s3
  s3:
    keyId: AKIA
    secret: shhh
`,
			wantErr: false,
		},
		{
			name: "ConnectionSecret s3 with unknown key rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ConnectionSecret
metadata:
  name: my_s3
spec:
  type: s3
  s3:
    keyId: AKIA
  foo: bar
`,
			wantErr: true,
		},
		{
			name: "Table selectedStyle accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: sales
spec:
  dataset: revenue
  selectedStyle: corporate-style
`,
			wantErr: false,
		},
		{
			name: "Table selectedStyle typo rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: sales
spec:
  dataset: revenue
  selectedStyl: corporate-style
`,
			wantErr: true,
		},
		{
			name: "LayoutPage selectedStyle accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  selectedStyle: corporate-style
  children:
    - kind: Table
      ref: sales_table
`,
			wantErr: false,
		},
		{
			name: "ReportArtefact selectedStyle accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: report
spec:
  filename: report.pdf
  title: Report
  selectedStyle: corporate-style
`,
			wantErr: false,
		},
		{
			name: "ReportArtefact selectedStyle typo rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata:
  name: report
spec:
  filename: report.pdf
  title: Report
  selectedStyl: corporate-style
`,
			wantErr: true,
		},
		{
			name: "inline layout child selectedStyle accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: Text
      spec:
        value: hello
        selectedStyle: corporate-style
`,
			wantErr: false,
		},
		{
			name: "Asset with localPath source valid",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata:
  name: logo
spec:
  type: image
  mediaType: image/png
  source:
    localPath: ./logo.png
`,
			wantErr: false,
		},
		{
			name: "Asset source with two variants rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Asset
metadata:
  name: logo
spec:
  type: image
  mediaType: image/png
  source:
    localPath: ./logo.png
    remoteURL: https://example.com/logo.png
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

// TestValidate_RuleSet covers the RuleSet kind and the ruleset attribute: valid
// object/string content, closed content and scenario-rule objects, and the
// attribute on the component/layout kinds that support it.
func TestValidate_RuleSet(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "RuleSet with object content valid",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec:
  content:
    scenarios:
      pl:
        name: PLAN
        colorIndex: 50
        sortIndex: 900
    fallback:
      name: Series
      group: Series
      colorIndex: 10
      sortIndex: 120
`,
			wantErr: false,
		},
		{
			name: "RuleSet with string content valid",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec:
  content: '{"scenarios": {"pl": {"sortIndex": 900}}}'
`,
			wantErr: false,
		},
		{
			name: "RuleSet without content rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec: {}
`,
			wantErr: true,
		},
		{
			name: "RuleSet scenario entry with group rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec:
  content:
    scenarios:
      pl:
        group: Series
`,
			wantErr: true,
		},
		{
			name: "RuleSet scenario colorIndex outside the four slots rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec:
  content:
    scenarios:
      pl:
        colorIndex: 25
`,
			wantErr: true,
		},
		{
			name: "RuleSet fallback colorIndex outside the four slots rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec:
  content:
    fallback:
      colorIndex: 40
`,
			wantErr: true,
		},
		{
			name: "RuleSet unknown content key rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: RuleSet
metadata:
  name: corporate_rules
spec:
  content:
    scenarioss:
      pl:
        name: PLAN
`,
			wantErr: true,
		},
		{
			name: "Table ruleset accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: sales
spec:
  dataset: revenue
  ruleset: corporate_rules
`,
			wantErr: false,
		},
		{
			name: "Table ruleset typo rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Table
metadata:
  name: sales
spec:
  dataset: revenue
  rulesett: corporate_rules
`,
			wantErr: true,
		},
		{
			name: "ChartTime ruleset accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartTime
metadata:
  name: chart
spec:
  dataset: revenue
  ruleset: inherited-page
`,
			wantErr: false,
		},
		{
			name: "ChartStructure ruleset accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartStructure
metadata:
  name: chart
spec:
  dataset: revenue
  ruleset: inherited-closest
`,
			wantErr: false,
		},
		{
			name: "LayoutPage ruleset accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  ruleset: corporate_rules
  children:
    - kind: Table
      ref: sales_table
`,
			wantErr: false,
		},
		{
			name: "inline layout child ruleset accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: LayoutCard
      spec:
        children:
          - kind: Table
            ref: sales_table
        ruleset: inherited-page
`,
			wantErr: false,
		},
		{
			name: "Text ruleset rejected (unsupported kind)",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Text
metadata:
  name: note
spec:
  value: hello
  ruleset: corporate_rules
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

// TestValidate_Scale verifies the tightened scale field (Issue 8): the keywords
// none/auto, positive numbers and positive numeric strings are accepted, while a
// misspelled keyword is rejected.
func TestValidate_Scale(t *testing.T) {
	cases := []struct {
		scale   string
		wantErr bool
	}{
		{"none", false},
		{"auto", false},
		{"0.8", false},   // numeric string (documented form)
		{`"0.8"`, false}, // explicitly quoted numeric string
		{"1.2", false},
		{"atuo", true}, // typo of "auto"
		{"abc", true},
	}
	for _, c := range cases {
		t.Run(c.scale, func(t *testing.T) {
			yaml := "apiVersion: bino.bi/v1alpha1\nkind: Text\nmetadata:\n  name: t\nspec:\n  value: hi\n  scale: " + c.scale + "\n"
			err := Validate([]byte(yaml))
			if c.wantErr && err == nil {
				t.Errorf("scale %q: expected error, got nil", c.scale)
			}
			if !c.wantErr && err != nil {
				t.Errorf("scale %q: expected valid, got: %v", c.scale, err)
			}
		})
	}
}

// TestValidate_XYCharts covers the ChartScatter/ChartBubble spec defs:
// dual-form measure mappings (bare token vs object), the measure-token
// pattern, required properties per kind, and the closed sub-objects.
func TestValidate_XYCharts(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "scatter minimal bare tokens",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
`,
			wantErr: false,
		},
		{
			name: "scatter object-form axes with iso and facet",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x:
    measure: ac1
    label: Margin
    unit: "%"
    min: 0
    max: 40
    refLine: 20
  y:
    measure: ac2
    label: Net sales
    unit: mEUR
    highlight:
      from: 30
  iso:
    values: [100, 200, 300]
    label: Gross profit
    unit: mUSD
    highlight:
      from: 300
  level: category
  seriesLevel: rowgroup
  facet:
    level: rowgroup
    columns: 3
  labels:
    points: auto
    max: 12
  legend:
    show: true
    position: bottom
  aspect: "21:9"
  limit: 50
  scale: none
  ruleset: inherited-page
`,
			wantErr: false,
		},
		{
			name: "scatter variance token with sentiment suffix",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: variance_scatter
spec:
  dataset: product_data
  x: drac1_pl1_pos
  y: dac1_pp1
`,
			wantErr: false,
		},
		{
			name: "scatter variance token with operation sentiment",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: variance_scatter
spec:
  dataset: product_data
  x: dac1_pl1_op
  y: drac1_pl1_opinv
`,
			wantErr: false,
		},
		{
			name: "scatter unknown sentiment suffix rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: variance_scatter
spec:
  dataset: product_data
  x: dac1_pl1_opx
  y: ac1
`,
			wantErr: true,
		},
		{
			name: "scatter tick step, iso factor and label side",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: { measure: ac1, min: 0, max: 150, step: 10, titlePosition: beside }
  y: ac2
  legend: { align: center }
  iso:
    values: [0.5, 1, 2]
    factor: 0.001
  labels:
    points: [T18, { name: T15, side: nw }, { name: M32 }]
`,
			wantErr: false,
		},
		{
			name: "bubble decimals, legend exclude and style fills",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: product_data
  x: { measure: ac1, decimals: 2 }
  y: { measure: ac2, label: "Relative\nmarket share", titlePosition: beside }
  size: { measure: ac3, decimals: 0 }
  legend: { exclude: ["Existing"] }
---
apiVersion: bino.bi/v1alpha1
kind: ComponentStyle
metadata:
  name: total_outlined
spec:
  content:
    bn-chart-bubble:
      seriesFills: [solid, outline]
      shareColors: ["#FFCC55"]
`,
			wantErr: false,
		},
		{
			name: "bubble slice value, values always, legend inside, side per panel and series names",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: product_data
  x: ac1
  y: ac2
  size: ac3
  share: { measure: ac4, labels: [Total] }
  facet: { level: rowgroup }
  legend: { position: inside }
  labels:
    values: always
    points: [IT, { name: IT, side: s, panel: India }]
---
apiVersion: bino.bi/v1alpha1
kind: ComponentStyle
metadata:
  name: segments
spec:
  content:
    bn-chart-bubble:
      seriesNames: [IT, Total]
`,
			wantErr: false,
		},
		{
			name: "bubble values sometimes rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: product_data
  x: ac1
  y: ac2
  size: ac3
  labels: { values: sometimes }
`,
			wantErr: true,
		},
		{
			name: "bubble decimals below 0 rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: product_data
  x: ac1
  y: ac2
  size: { measure: ac3, decimals: -1 }
`,
			wantErr: true,
		},
		{
			name: "series fill unknown rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ComponentStyle
metadata:
  name: total_outlined
spec:
  content:
    bn-chart-bubble:
      seriesFills: [hollow]
`,
			wantErr: true,
		},
		{
			name: "scatter label side unknown rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  labels:
    points: [{ name: T15, side: up }]
`,
			wantErr: true,
		},
		{
			name: "scatter iso factor of 0 rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  iso:
    values: auto
    factor: 0
`,
			wantErr: true,
		},
		{
			name: "scatter iso values auto",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  iso:
    values: auto
`,
			wantErr: false,
		},
		{
			name: "scatter labels explicit point list",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  labels:
    points: [RX-2000, X2-200]
    values: false
`,
			wantErr: false,
		},
		{
			name: "scatter invalid scenario slot rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac5
  y: ac2
`,
			wantErr: true,
		},
		{
			name: "scatter malformed variance token rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: dxac1_pp1
  y: ac2
`,
			wantErr: true,
		},
		{
			name: "scatter missing y rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
`,
			wantErr: true,
		},
		{
			name: "scatter spec typo rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  serieslevel: rowgroup
`,
			wantErr: true,
		},
		{
			name: "scatter facet without level rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  facet:
    columns: 2
`,
			wantErr: true,
		},
		{
			name: "scatter size rejected (bubble-only property)",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartScatter
metadata:
  name: products
spec:
  dataset: product_data
  x: ac1
  y: ac2
  size: ac3
`,
			wantErr: true,
		},
		{
			name: "bubble minimal bare tokens",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: business_units
  x: ac1
  y: ac2
  size: ac3
`,
			wantErr: false,
		},
		{
			name: "bubble size object with scaling group and share",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: business_units
  x: ac1
  y: ac2
  size:
    measure: ac3
    label: Net sales
    unit: mEUR
    group: netsales_area
  share: ac4
  compareWith: pp
`,
			wantErr: false,
		},
		{
			name: "bubble missing size rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: business_units
  x: ac1
  y: ac2
`,
			wantErr: true,
		},
		{
			name: "bubble invalid compareWith rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: business_units
  x: ac1
  y: ac2
  size: ac3
  compareWith: py
`,
			wantErr: true,
		},
		{
			name: "bubble iso rejected (scatter-only property)",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBubble
metadata:
  name: portfolio
spec:
  dataset: business_units
  x: ac1
  y: ac2
  size: ac3
  iso:
    values: auto
`,
			wantErr: true,
		},
		{
			name: "scatter ref child override without required axes accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: ChartScatter
      ref: products
      spec:
        chartTitle: Override
`,
			wantErr: false,
		},
		{
			name: "scatter inline child without axes rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: ChartScatter
      spec:
        dataset: product_data
`,
			wantErr: true,
		},
		{
			name: "bubble grid child inline accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Grid
metadata:
  name: overview
spec:
  rowHeaders: [Portfolio]
  columnHeaders: [Actual]
  children:
    - kind: ChartBubble
      row: 0
      column: 0
      spec:
        dataset: business_units
        x: ac1
        y: ac2
        size: ac3
`,
			wantErr: false,
		},
		{
			name: "scatter tree node ref accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"b"}]'
  nodes:
    - id: a
      kind: ChartScatter
      ref: products
`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

func TestValidate_TreeNodeLayoutCard(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "layout card tree node inline accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"b"}]'
  nodes:
    - id: a
      kind: LayoutCard
      spec:
        children:
          - kind: Text
            spec:
              value: Hello
`,
			wantErr: false,
		},
		{
			name: "layout card tree node ref accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"b"}]'
  nodes:
    - id: a
      kind: LayoutCard
      ref: summary_card
`,
			wantErr: false,
		},
		{
			name: "layout card tree node inline without children rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"b"}]'
  nodes:
    - id: a
      kind: LayoutCard
      spec:
        titleBusinessUnit: Sales
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

// TestValidate_ChartBullet covers the ChartBullet spec defs: the plain
// scenario-slot pattern (variance tokens rejected), dual-form actual/target
// mappings, the ranges array, the mode enums, and the closed sub-objects.
func TestValidate_ChartBullet(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "bullet minimal dataset only",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
`,
			wantErr: false,
		},
		{
			name: "bullet bare token measures",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  actual: ac1
  target: pl1
`,
			wantErr: false,
		},
		{
			name: "bullet object-form measures with all options",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  chartTitle: KPI overview
  actual:
    measure: ac1
    label: AC
    unit: EUR k
  target:
    measure: pl1
    label: Plan
  ranges: [0.6, 0.9]
  normalize: none
  variances: none
  level: category
  order: ac1
  orderDirection: desc
  limit: 6
  labels:
    show: auto
    decimals: 0
  filter: "rowGroup = 'Revenue'"
  scale: none
  selectedStyle: kpi-style
  ruleset: inherited-page
`,
			wantErr: false,
		},
		{
			name: "bullet missing dataset rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  actual: ac1
`,
			wantErr: true,
		},
		{
			name: "bullet variance token rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  actual: drac1_pl1
`,
			wantErr: true,
		},
		{
			name: "bullet invalid scenario slot rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  target: banana
`,
			wantErr: true,
		},
		{
			name: "bullet invalid normalize rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  normalize: percent
`,
			wantErr: true,
		},
		{
			name: "bullet invalid variances rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  variances: "on"
`,
			wantErr: true,
		},
		{
			name: "bullet invalid level rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  level: series
`,
			wantErr: true,
		},
		{
			name: "bullet ranges with string entry rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  ranges: [0.6, high]
`,
			wantErr: true,
		},
		{
			name: "bullet empty ranges rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  ranges: []
`,
			wantErr: true,
		},
		{
			name: "bullet three ranges rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  ranges: [0.5, 0.7, 0.9]
`,
			wantErr: true,
		},
		{
			name: "bullet unknown property rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  aspect: "16:9"
`,
			wantErr: true,
		},
		{
			name: "bullet target object unknown field rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  target:
    measure: pl1
    refLine: 20
`,
			wantErr: true,
		},
		{
			name: "bullet labels unknown field rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: ChartBullet
metadata:
  name: kpis
spec:
  dataset: kpi_data
  labels:
    show: auto
    points: all
`,
			wantErr: true,
		},
		{
			name: "bullet ref child override without dataset accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: ChartBullet
      ref: kpis
      spec:
        chartTitle: Override
`,
			wantErr: false,
		},
		{
			name: "bullet inline child without dataset rejected",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata:
  name: page
spec:
  children:
    - kind: ChartBullet
      spec:
        actual: ac1
`,
			wantErr: true,
		},
		{
			name: "bullet tree node ref accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Tree
metadata:
  name: drivers
spec:
  edges: '[{"from":"a","to":"b"}]'
  nodes:
    - id: a
      kind: ChartBullet
      ref: kpis
`,
			wantErr: false,
		},
		{
			name: "bullet grid child inline accepted",
			yaml: `
apiVersion: bino.bi/v1alpha1
kind: Grid
metadata:
  name: overview
spec:
  rowHeaders: [KPIs]
  columnHeaders: [Actual]
  children:
    - kind: ChartBullet
      row: 0
      column: 0
      spec:
        dataset: kpi_data
        target: pl1
`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

// TestValidate_ChartLevel covers the level enum on ChartStructure and
// ChartTime: it must accept every aggregation level the template engine
// supports (rowGroup/category/subCategory plus index variants, and auto)
// and reject unknown values such as the historic "rowcategory". On a
// ChartTime the field has no effect any more, but its enum stays as it was.
func TestValidate_ChartLevel(t *testing.T) {
	kinds := []string{"ChartStructure", "ChartTime"}
	cases := []struct {
		level   string
		wantErr bool
	}{
		{"auto", false},
		{"rowgroup", false},
		{"rowgroupindex", false},
		{"category", false},
		{"categoryindex", false},
		{"subcategory", false},
		{"subcategoryindex", false},
		{"rowcategory", true}, // not an engine level; was wrongly allowed
		{"foo", true},
	}
	for _, kind := range kinds {
		for _, c := range cases {
			t.Run(kind+"/"+c.level, func(t *testing.T) {
				yaml := "apiVersion: bino.bi/v1alpha1\nkind: " + kind + "\nmetadata:\n  name: c\nspec:\n  dataset: d\n  level: " + c.level + "\n"
				err := Validate([]byte(yaml))
				if c.wantErr && err == nil {
					t.Errorf("level %q: expected validation error, got nil", c.level)
				}
				if !c.wantErr && err != nil {
					t.Errorf("level %q: expected valid, got: %v", c.level, err)
				}
			})
		}
	}
}

// TestValidate_ChartTimeFieldsWithoutEffect keeps level, order, orderDirection
// and limit valid on a ChartTime. The template engine does not read them, but
// existing reports set them and must not start to fail.
func TestValidate_ChartTimeFieldsWithoutEffect(t *testing.T) {
	yaml := "apiVersion: bino.bi/v1alpha1\nkind: ChartTime\nmetadata:\n  name: c\nspec:\n  dataset: d\n" +
		"  level: category\n  order: ac1\n  orderDirection: desc\n  limit: 12\n"
	if err := Validate([]byte(yaml)); err != nil {
		t.Errorf("expected valid, got: %v", err)
	}
}

// TestValidate_ComponentStyleFillpattern pins the fill pattern names. 'fc' is
// the deprecated name of 'hatched' and stays valid.
func TestValidate_ComponentStyleFillpattern(t *testing.T) {
	cases := []struct {
		pattern string
		wantErr bool
	}{
		{"solid", false},
		{"hatched", false},
		{"outlined", false},
		{"fc", false},
		{"dotted", true},
	}
	for _, c := range cases {
		t.Run(c.pattern, func(t *testing.T) {
			yaml := "apiVersion: bino.bi/v1alpha1\nkind: ComponentStyle\nmetadata:\n  name: theme\nspec:\n  content:\n" +
				"    bn-chart-time:\n      barStyles:\n        fc:\n          fillpattern: " + c.pattern + "\n"
			err := Validate([]byte(yaml))
			if c.wantErr && err == nil {
				t.Errorf("fillpattern %q: expected validation error, got nil", c.pattern)
			}
			if !c.wantErr && err != nil {
				t.Errorf("fillpattern %q: expected valid, got: %v", c.pattern, err)
			}
		})
	}
}

// TestValidate_OrderAuto pins spec.order: auto on every kind whose template
// engine component treats it as silent auto-detection, and on ChartTime, where
// order has no effect any more but stays valid.
func TestValidate_OrderAuto(t *testing.T) {
	for _, kind := range []string{"Table", "ChartStructure", "ChartTime", "ChartBullet"} {
		t.Run(kind, func(t *testing.T) {
			yaml := "apiVersion: bino.bi/v1alpha1\nkind: " + kind + "\nmetadata:\n  name: c\nspec:\n  dataset: d\n  order: auto\n"
			if err := Validate([]byte(yaml)); err != nil {
				t.Errorf("order: auto should be valid on %s, got: %v", kind, err)
			}
		})
	}
}

// TestValidate_OrderRejectsUnknown keeps the order enum closed next to auto.
func TestValidate_OrderRejectsUnknown(t *testing.T) {
	for _, kind := range []string{"Table", "ChartStructure", "ChartTime"} {
		t.Run(kind, func(t *testing.T) {
			yaml := "apiVersion: bino.bi/v1alpha1\nkind: " + kind + "\nmetadata:\n  name: c\nspec:\n  dataset: d\n  order: automatic\n"
			if err := Validate([]byte(yaml)); err == nil {
				t.Errorf("order: automatic on %s: expected validation error, got nil", kind)
			}
		})
	}
}

// TestValidate_DimensionKeySpelling: the index columns are named categoryIndex,
// so the order, level and titleOrder fields below take the column name too, next
// to the lowercase key. The level of the other charts takes only lowercase keys.
// A dataset default (constants.spec) never refused the column name.
func TestValidate_DimensionKeySpelling(t *testing.T) {
	categories := []string{"category", "categoryindex", "categoryIndex", "rowgroup", "rowGroup", "rowgroupindex", "rowGroupIndex"}
	all := append([]string{"subcategory", "subCategory", "subcategoryindex", "subCategoryIndex"}, categories...)
	for _, c := range []struct {
		kind, field string
		accepted    []string
	}{
		{"ChartStructure", "order", categories},
		{"ChartStructure", "level", all},
		{"ChartTime", "order", categories},
		{"ChartTime", "level", all},
		{"ChartBullet", "order", all},
		{"Table", "order", all},
		{"LayoutPage", "titleOrder", all},
		{"LayoutCard", "titleOrder", all},
	} {
		check := func(value string) error {
			doc := "apiVersion: bino.bi/v1alpha1\nkind: " + c.kind + "\nmetadata:\n  name: c\nspec:\n  " + c.field + ": '" + value + "'\n"
			if c.field != "titleOrder" {
				doc += "  dataset: d\n"
			}
			return Validate([]byte(doc))
		}
		for _, value := range c.accepted {
			if err := check(value); err != nil {
				t.Errorf("%s %s %q should be valid, got: %v", c.kind, c.field, value, err)
			}
		}
		for _, value := range []string{"CATEGORYINDEX", "category_index", "categoryIndex2", "columnGroup"} {
			if err := check(value); err == nil {
				t.Errorf("%s %s %q: expected validation error, got nil", c.kind, c.field, value)
			}
		}
	}
}

// TestValidate_TableOrderTokens pins the Table order grammar: dimensions,
// scenarios and variances, the last two with an optional @<setname> bucket.
// titleOrder of a page or card feeds an inheriting Table, so it takes the same.
func TestValidate_TableOrderTokens(t *testing.T) {
	docs := map[string]func(order string) string{
		"Table": func(o string) string {
			return "kind: Table\nmetadata:\n  name: c\nspec:\n  dataset: d\n  order: '" + o + "'\n"
		},
		"LayoutPage": func(o string) string {
			return "kind: LayoutPage\nmetadata:\n  name: p\nspec:\n  titleOrder: '" + o + "'\n"
		},
		"LayoutCard": func(o string) string {
			return "kind: LayoutCard\nmetadata:\n  name: c\nspec:\n  titleOrder: '" + o + "'\n"
		},
	}
	accepted := []string{"dac1_pp1", "dac1_pp1_pos", "drac1_pl1_pos@_November", "rowgroupindex,dac1_pp1", "subcategory",
		"ac1@_November", "rowGroupIndex,drfc1_pp1_opinv", "dpp1_ac1_op@Q1 2026"}
	rejected := []string{"dac1_pp1_xx", "dac5_pp1", "ac1@", "category@_November", "ac1,", "automatic",
		"rowgroupindex, ac1", "ac1 ,pp1", "AC1", "ROWGROUPINDEX"}
	for kind, doc := range docs {
		for _, order := range accepted {
			if err := Validate([]byte("apiVersion: bino.bi/v1alpha1\n" + doc(order))); err != nil {
				t.Errorf("%s order %q should be valid, got: %v", kind, order, err)
			}
		}
		for _, order := range rejected {
			if err := Validate([]byte("apiVersion: bino.bi/v1alpha1\n" + doc(order))); err == nil {
				t.Errorf("%s order %q: expected validation error, got nil", kind, order)
			}
		}
	}
}

// TestValidate_TableCategoryIntervalPosition pins the type of the field: an
// integer from 0 up.
func TestValidate_TableCategoryIntervalPosition(t *testing.T) {
	doc := func(value string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: c\nspec:\n  dataset: d\n  interval: setname\n  categoryIntervalPosition: " + value + "\n"
	}
	for _, value := range []string{"0", "1", "8"} {
		if err := Validate([]byte(doc(value))); err != nil {
			t.Errorf("categoryIntervalPosition %s should be valid, got: %v", value, err)
		}
	}
	for _, value := range []string{"-1", "1.5", "'2'", "last"} {
		if err := Validate([]byte(doc(value))); err == nil {
			t.Errorf("categoryIntervalPosition %s: expected validation error, got nil", value)
		}
	}
}

// TestValidate_TableCalculationScheme pins the types of runningSum,
// thereofPosition and varianceWaterfall.
func TestValidate_TableCalculationScheme(t *testing.T) {
	doc := func(field, value string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: Table\nmetadata:\n  name: c\nspec:\n  dataset: d\n  " + field + ": " + value + "\n"
	}
	valid := map[string][]string{
		"runningSum":        {"true", "false"},
		"thereofPosition":   {"below", "above"},
		"varianceWaterfall": {"true", "false"},
	}
	invalid := map[string][]string{
		"runningSum":        {"1", "'true'", "group"},
		"thereofPosition":   {"top", "Above", "true", "1"},
		"varianceWaterfall": {"1", "'true'", "bars"},
	}
	for field, values := range valid {
		for _, value := range values {
			if err := Validate([]byte(doc(field, value))); err != nil {
				t.Errorf("%s %s should be valid, got: %v", field, value, err)
			}
		}
	}
	for field, values := range invalid {
		for _, value := range values {
			if err := Validate([]byte(doc(field, value))); err == nil {
				t.Errorf("%s %s: expected validation error, got nil", field, value)
			}
		}
	}
}

// TestValidate_Internationalization pins the typed spec.content: built-in tokens
// and free-form keys are both accepted, but values must be strings.
//
// Note what is deliberately NOT rejected: a mistyped token like `global.acl`.
// Free-form keys must stay legal because Text components read `t('my.key')`,
// so the tail is `additionalProperties: {type: string}` and never `false`.
// Tightening that would break the documented Text workflow; catching typos
// belongs in a lint rule, which can name the file and line.
func TestValidate_Internationalization(t *testing.T) {
	doc := func(spec string) string {
		return "apiVersion: bino.bi/v1alpha1\nkind: Internationalization\nmetadata:\n  name: labels\nspec:\n" + spec
	}

	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name:    "built-in tokens accepted",
			yaml:    doc("  code: en\n  content:\n    global.ac1: Actual\n    bn-table.thereof: of which\n    bn-title.SEPARATOR_WS: \"; \"\n"),
			wantErr: false,
		},
		{
			// The engine renamed these two keys and still reads the old names,
			// so content written for an older engine must keep validating.
			name:    "deprecated token names still accepted",
			yaml:    doc("  code: en\n  content:\n    bn-table.there_of: of which\n    bn-title.SEPERATOR_WS: \"; \"\n"), //nolint:misspell // old engine key
			wantErr: false,
		},
		{
			name:    "free-form key accepted",
			yaml:    doc("  code: de\n  content:\n    report.title: Umsatzübersicht\n"),
			wantErr: false,
		},
		{
			name:    "mistyped token still accepted (see doc comment)",
			yaml:    doc("  code: en\n  content:\n    global.acl: Actual\n"),
			wantErr: false,
		},
		{
			name:    "JSON string content accepted",
			yaml:    doc(`  code: en` + "\n" + `  content: '{"global.ac1":"Actual"}'` + "\n"),
			wantErr: false,
		},
		{
			name:    "named namespace accepted",
			yaml:    doc("  code: de\n  namespace: audited\n  content:\n    global.ac1: Ist\n"),
			wantErr: false,
		},
		{
			name:    "numeric value rejected",
			yaml:    doc("  code: en\n  content:\n    report.year: 2024\n"),
			wantErr: true,
		},
		{
			// yaml.v3 only treats true/True/TRUE as booleans, so this is the
			// form that actually reaches the validator as a bool.
			name:    "boolean value rejected",
			yaml:    doc("  code: en\n  content:\n    global.ac1: true\n"),
			wantErr: true,
		},
		{
			name:    "nested content rejected",
			yaml:    doc("  code: en\n  content:\n    global:\n      ac1: Actual\n"),
			wantErr: true,
		},
		{
			name:    "missing content rejected",
			yaml:    doc("  code: en\n"),
			wantErr: true,
		},
		{
			name:    "spec key typo rejected",
			yaml:    doc("  code: en\n  contnet:\n    global.ac1: Actual\n"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if tt.wantErr && err == nil {
				t.Errorf("expected validation error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected valid, got error: %v", err)
			}
		})
	}
}

// TestValidate_Annotation covers the Annotation and AnnotationList kinds.
func TestValidate_Annotation(t *testing.T) {
	head := "apiVersion: bino.bi/v1alpha1\nkind: Annotation\nmetadata:\n  name: a\nspec:\n"
	target := "  target: { kind: ChartTime, name: c }\n"
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{"marker by default", head + target, false},
		{"marker with a point and texts", head + "  target: { kind: Table, name: t, point: { rowGroup: a, category: b, subCategory: c, scenario: ac1, row: subtotal, part: element } }\n  title: T\n  text: x\n  color: negative\n", false},
		{"frame", head + "  mark: frame\n" + target, false},
		{"arrow with to", head + "  mark: arrow\n" + target + "  to: { kind: ChartTime, name: c, point: { date: \"2024-01-01\", part: total } }\n", false},
		{"date with time", head + "  target: { kind: ChartTime, name: c, point: { date: \"2024-01-01T09:00:00\" } }\n", false},
		{"arrow without to", head + "  mark: arrow\n" + target, true},
		{"to on a marker", head + target + "  to: { kind: ChartTime, name: c }\n", true},
		{"frame around two points", head + "  mark: frame\n" + target + "  to: { kind: ChartTime, name: c }\n", false},
		{"to on a pointer", head + "  mark: pointer\n" + target + "  to: { kind: ChartTime, name: c }\n", true},
		{"unknown mark", head + "  mark: circle\n" + target, true},
		{"no target", head + "  title: T\n", true},
		{"target without name", head + "  target: { kind: ChartTime }\n", true},
		{"target of a kind without marks", head + "  target: { kind: DataSet, name: c }\n", true},
		{"unknown point field", head + "  target: { kind: ChartTime, name: c, point: { year: \"2024\" } }\n", true},
		{"unknown part", head + "  target: { kind: ChartTime, name: c, point: { part: bar } }\n", true},
		{"unknown row", head + "  target: { kind: Table, name: c, point: { row: grand } }\n", true},
		{"bad date", head + "  target: { kind: ChartTime, name: c, point: { date: \"Jan 2024\" } }\n", true},
		{"color that is no name", head + target + "  color: \"#ff0000\"\n", true},
		{"unknown field", head + target + "  label: \"1\"\n", true},
		{"list document", "apiVersion: bino.bi/v1alpha1\nkind: AnnotationList\nmetadata:\n  name: l\nspec:\n  annotations: [a, b]\n", false},
		{"list without a name in it", "apiVersion: bino.bi/v1alpha1\nkind: AnnotationList\nmetadata:\n  name: l\nspec:\n  annotations: [\"\"]\n", true},
		{"list with an unknown field", "apiVersion: bino.bi/v1alpha1\nkind: AnnotationList\nmetadata:\n  name: l\nspec:\n  items: []\n", true},
		{"list child without spec", "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: p\nspec:\n  children:\n    - kind: AnnotationList\n", false},
		{"list child with names", "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: p\nspec:\n  children:\n    - kind: AnnotationList\n      spec: { annotations: [a] }\n", false},
		{"list child with an unknown field", "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: p\nspec:\n  children:\n    - kind: AnnotationList\n      spec: { items: [a] }\n", true},
		{"annotation is no layout child", "apiVersion: bino.bi/v1alpha1\nkind: LayoutPage\nmetadata:\n  name: p\nspec:\n  children:\n    - kind: Annotation\n      ref: a\n", true},
		{"style section", "apiVersion: bino.bi/v1alpha1\nkind: ComponentStyle\nmetadata:\n  name: s\nspec:\n  content:\n    bn-annotation: { color: \"#000\", colors: { brand: \"#111\" } }\n", false},
		{"style section with a typo", "apiVersion: bino.bi/v1alpha1\nkind: ComponentStyle\nmetadata:\n  name: s\nspec:\n  content:\n    bn-annotation: { shade: \"#000\" }\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]byte(tt.yaml))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
