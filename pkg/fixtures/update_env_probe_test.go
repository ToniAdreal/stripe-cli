package fixtures

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Probe699: three line shapes from the 04:41 transcription model, run against
// the real fork patch. Each case asserts the desired end state.
func probe699Run(t *testing.T, before string) string {
	t.Helper()
	fs := afero.NewMemMapFs()
	fxt := Fixture{
		Fs: fs,
		Responses: map[string]gjson.Result{
			"cus": gjson.Parse(`{"id": "cus_123"}`),
		},
		FixtureData: FixtureData{
			Env: map[string]string{"CUSTOMER_ID": "${cus:id}"},
		},
	}
	wd, _ := os.Getwd()
	envFile := filepath.Join(wd, ".env")
	require.NoError(t, fs.MkdirAll(wd, os.ModePerm))
	require.NoError(t, afero.WriteFile(fs, envFile, []byte(before), os.ModePerm))
	require.NoError(t, fxt.updateEnv(fxt.FixtureData.Env))
	after, err := afero.ReadFile(fs, envFile)
	require.NoError(t, err)
	return string(after)
}

func TestProbe699ExportTab(t *testing.T) {
	after := probe699Run(t, "export\tCUSTOMER_ID=cus_old\nOTHER=keep\n")
	require.Equal(t, "export\tCUSTOMER_ID=\"cus_123\"\nOTHER=keep\n", after)
}

func TestProbe699CRLF(t *testing.T) {
	after := probe699Run(t, "OTHER=keep\r\nCUSTOMER_ID=cus_old\r\n")
	require.Equal(t, "OTHER=keep\r\nCUSTOMER_ID=\"cus_123\"\r\n", after)
}

func TestProbe699InlineComment(t *testing.T) {
	after := probe699Run(t, "CUSTOMER_ID=cus_old # keep me\nOTHER=keep\n")
	require.Equal(t, "CUSTOMER_ID=\"cus_123\" # keep me\nOTHER=keep\n", after)
}

func TestProbe699CRLFAppendMissing(t *testing.T) {
	fs := afero.NewMemMapFs()
	fxt := Fixture{
		Fs:        fs,
		Responses: map[string]gjson.Result{"cus": gjson.Parse(`{"id": "cus_123"}`)},
		FixtureData: FixtureData{Env: map[string]string{
			"CUSTOMER_ID":  "${cus:id}",
			"PRICE_LOOKUP": "basic",
		}},
	}
	wd, _ := os.Getwd()
	envFile := filepath.Join(wd, ".env")
	require.NoError(t, fs.MkdirAll(wd, os.ModePerm))
	require.NoError(t, afero.WriteFile(fs, envFile, []byte("CUSTOMER_ID=cus_old\r\n"), os.ModePerm))
	require.NoError(t, fxt.updateEnv(fxt.FixtureData.Env))
	after, err := afero.ReadFile(fs, envFile)
	require.NoError(t, err)
	require.Equal(t, "CUSTOMER_ID=\"cus_123\"\r\nPRICE_LOOKUP=\"basic\"\r\n", string(after))
}

func TestProbe699HashInQuotedValueNotComment(t *testing.T) {
	after := probe699Run(t, "CUSTOMER_ID=\"cus # old\"\nOTHER=keep\n")
	require.Equal(t, "CUSTOMER_ID=\"cus_123\"\nOTHER=keep\n", after)
}

func TestProbe699ExportLikeKeyNotStripped(t *testing.T) {
	// A key literally named exportFOO must not lose its "export" prefix.
	fs := afero.NewMemMapFs()
	fxt := Fixture{
		Fs:          fs,
		Responses:   map[string]gjson.Result{},
		FixtureData: FixtureData{Env: map[string]string{"exportFOO": "new"}},
	}
	wd, _ := os.Getwd()
	envFile := filepath.Join(wd, ".env")
	require.NoError(t, fs.MkdirAll(wd, os.ModePerm))
	require.NoError(t, afero.WriteFile(fs, envFile, []byte("exportFOO=old\n"), os.ModePerm))
	require.NoError(t, fxt.updateEnv(fxt.FixtureData.Env))
	after, err := afero.ReadFile(fs, envFile)
	require.NoError(t, err)
	require.Equal(t, "exportFOO=\"new\"\n", string(after))
}
