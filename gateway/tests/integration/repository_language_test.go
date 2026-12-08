package integration_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (s *gatewaySuite) TestRepositoryLanguageIsEnglish() {
	// Arrange
	root, err := filepath.Abs("../../..")
	s.Require().NoError(err)
	command := exec.CommandContext(s.T().Context(), "git", "-C", root,
		"ls-files", "--cached", "--others", "--exclude-standard", "-z")
	files, err := command.Output()
	s.Require().NoError(err)
	// Act / Assert: scan tracked text, excluding generated local artifacts and binary files.
	for filename := range strings.SplitSeq(strings.TrimSuffix(string(files), "\x00"), "\x00") {
		data, readErr := os.ReadFile(filepath.Join(root, filename))
		if errors.Is(readErr, os.ErrNotExist) {
			continue
		}

		s.Require().NoError(readErr)

		if !utf8.Valid(data) {
			continue
		}

		index := bytes.IndexFunc(data, func(character rune) bool {
			return unicode.Is(unicode.Cyrillic, character)
		})
		s.Equal(-1, index, "%s contains Cyrillic text; repository content must be English", filename)
	}
}
