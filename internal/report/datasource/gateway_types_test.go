package datasource

import "testing"

func TestGatewayReadableType(t *testing.T) {
	for _, c := range [][2]string{
		{"BLOB", "BLOB"},
		{"BLOB[]", "VARCHAR[]"},
		{"STRUCT(b BLOB, blob INTEGER)", "STRUCT(b VARCHAR, blob INTEGER)"},
		{`STRUCT("BLOB" BLOB)`, `STRUCT("BLOB" VARCHAR)`},
		{"MAP(BLOB, BLOB[])", "MAP(VARCHAR, VARCHAR[])"},
		{"STRUCT(a STRUCT(b BLOB))", "STRUCT(a STRUCT(b VARCHAR))"},
		{"BLOB[3]", "VARCHAR[3]"},
	} {
		if got := readableType(c[0]); got != c[1] {
			t.Errorf("%s -> %s, want %s", c[0], got, c[1])
		}
	}
}
