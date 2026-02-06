package pkg

import (
	"os"
	"strings"
	"testing"
)

func TestASCIIArt(t *testing.T) {
	file, err := os.ReadFile("./standard.txt")
	if err != nil {
		t.Error(err.Error())
		return
	}
	tolines := strings.Split(string(file), "\n")

	got := ASCIIArt("Hello", tolines)
	want := ` _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
`

	if got != want {
		t.Errorf("ASCIIArt(Hello) failed.\nExpected:\n%s\nGot:\n%s", want, got)
	}
}

func TestParseNewline(t *testing.T) {
	input := "Hello\r\nWorld"
	expected := []string{"Hello", "World"}

	result := ParseNewline(input)

	if len(result) != len(expected) {
		t.Fatalf("expected %d words, got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("expected %q, got %q", expected[i], result[i])
		}
	}
}

func TestReadBannerFile(t *testing.T) {
	lines, _ := ReadBannerFile("./standard.txt")

	if len(lines) == 0 {
		t.Error("ReadBannerFile failed to read the file.")
	}
}

func TestBuildBanner(t *testing.T) {
	lines, _ := ReadBannerFile("./standard.txt")
	words := []string{"Hello"}
	got := BuildBanner(lines, words)
	want := ` _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
`

	if got != want {
		t.Errorf("ASCIIArt(Hello) failed.\nExpected:\n%s\nGot:\n%s", want, got)
	}
}
