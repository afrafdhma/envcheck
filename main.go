package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

// EnvReport menyimpan hasil perbandingan .env dengan .env.example tanpa membocorkan nilai rahasia.
type EnvReport struct {
	Missing []string
	Empty   []string
	Extra   []string
	OK      bool
}

// ParseEnvFile hanya mengambil nama key dan status apakah nilainya kosong (tidak mengembalikan nilai).
func ParseEnvFile(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	keys := make(map[string]bool)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		keys[key] = val != ""
	}
	return keys, scanner.Err()
}

// CompareEnv membandingkan key dari .env terhadap .env.example.
func CompareEnv(examplePath, envPath string) (*EnvReport, error) {
	exKeys, err := ParseEnvFile(examplePath)
	if err != nil {
		return nil, err
	}
	envKeys, err := ParseEnvFile(envPath)
	if err != nil {
		return nil, err
	}

	rep := &EnvReport{}
	for k := range exKeys {
		hasVal, exists := envKeys[k]
		if !exists {
			rep.Missing = append(rep.Missing, k)
		} else if !hasVal {
			rep.Empty = append(rep.Empty, k)
		}
	}
	for k := range envKeys {
		if _, exists := exKeys[k]; !exists {
			rep.Extra = append(rep.Extra, k)
		}
	}
	sort.Strings(rep.Missing)
	sort.Strings(rep.Empty)
	sort.Strings(rep.Extra)
	rep.OK = len(rep.Missing) == 0 && len(rep.Empty) == 0
	return rep, nil
}

// FormatReport menampilkan laporan nama key saja (nilai rahasia tidak pernah ditampilkan).
func FormatReport(rep *EnvReport) string {
	var b strings.Builder
	if rep.OK {
		b.WriteString("VALID: semua variabel wajib tersedia dan terisi.\n")
	} else {
		b.WriteString("TIDAK VALID:\n")
	}
	if len(rep.Missing) > 0 {
		fmt.Fprintf(&b, "  Hilang (%d) : %s\n", len(rep.Missing), strings.Join(rep.Missing, ", "))
	}
	if len(rep.Empty) > 0 {
		fmt.Fprintf(&b, "  Kosong (%d) : %s\n", len(rep.Empty), strings.Join(rep.Empty, ", "))
	}
	if len(rep.Extra) > 0 {
		fmt.Fprintf(&b, "  Ekstra (%d) : %s\n", len(rep.Extra), strings.Join(rep.Extra, ", "))
	}
	return b.String()
}

func main() {
	example := flag.String("example", ".env.example", "Path ke file .env.example")
	envFile := flag.String("env", ".env", "Path ke file .env")
	flag.Parse()

	rep, err := CompareEnv(*example, *envFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}
	fmt.Print(FormatReport(rep))
	if !rep.OK {
		os.Exit(1)
	}
}
