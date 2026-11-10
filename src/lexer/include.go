package lexer

import (
	"log"
	"os"
	"path/filepath"
	"slices"
)

type HandlerInclude struct {
	fileTrack     []FileTrack
	filesSource   []FileSource
	filesMap      map[string]int
	replaces      []FileReplace
	replacesCount []int
	fileRef       int
}

type FileInclude struct {
	fileIdx  int
	lin, col int
}

type FileSource struct {
	lang     Lang
	filename string
	data     []rune
	length   int
	includes []FileInclude
	tokens   []int
	scopeHandler
	errors []TokenErr
}

type FileReplace struct {
	pos         int
	fSourceIdx  int
	includedIdx int
}

type FileTrack struct {
	fileIdx  int
	lin, col int
}

func (self *Scanner) addFileSource(fname string, importing bool) int {
	if importing {
		basepath := filepath.Dir(self.filesSource[self.fileRef].filename)
		fname = basepath + "/" + fname
	}

	// Gets the absolute path
	fname, err := filepath.Abs(fname)
	if err != nil {
		msg := "Filename [%s] invalid."
		log.Fatalf(msg, fname)
	}

	//Adds the file to the map
	if i, ok := self.filesMap[fname]; ok {
		return i
	}

	len_files := len(self.filesSource)
	self.filesMap[fname] = len_files

	// Gets the file content
	data, err := os.ReadFile(fname)
	if err != nil {
		msg := "File [%s] not found or unaccessible."
		log.Fatalf(msg, fname)
	}
	data_txt := []rune(string(data))

	// Adds the file to the files source
	self.filesSource = append(self.filesSource, FileSource{
		filename: fname,
		data:     data_txt,
		length:   len(data_txt),
	})
	self.replacesCount = append(self.replacesCount, 0)

	return len_files
}

func (self *Scanner) addInclude() {
	if self.filesMap == nil {
		return
	}

	includedIdx := self.addFileSource(self.token.Val, true)
	self.replaces = append(self.replaces, FileReplace{
		pos:         len(self.filesSource[self.fileRef].tokens),
		fSourceIdx:  self.fileRef,
		includedIdx: includedIdx,
	})
	self.replacesCount[includedIdx]++

	add_import := true
	for _, file := range self.filesSource[self.fileRef].includes {
		if includedIdx == file.fileIdx {
			add_import = false
			break
		}
	}

	if !add_import {
		return
	}

	self.filesSource[self.fileRef].includes = append(self.filesSource[self.fileRef].includes, FileInclude{
		fileIdx: includedIdx,
		lin:     self.token.Lin,
		col:     self.token.Col,
	})
}

func (self *Scanner) execReplaces() {
	if self.filesMap == nil {
		self.tokens = self._tokens
		return
	}

	cur := len(self.replaces)
	ftokens := make([][]int, len(self.filesSource))
	ftokens[0] = self.filesSource[0].tokens

	for ; cur > 0; cur-- {
		replace := self.replaces[cur-1]

		if len(ftokens[replace.fSourceIdx]) == 0 {
			ftokens[replace.fSourceIdx] = self.filesSource[replace.fSourceIdx].tokens
		}

		if len(ftokens[replace.includedIdx]) == 0 {
			ftokens[replace.includedIdx] = self.filesSource[replace.includedIdx].tokens
		}

		ftokens[replace.fSourceIdx] = slices.Concat(
			ftokens[replace.fSourceIdx][:replace.pos+1],
			ftokens[replace.includedIdx],
			ftokens[replace.fSourceIdx][replace.pos+1:],
		)

		self.replacesCount[replace.includedIdx]--
		if self.replacesCount[replace.includedIdx] == 0 {
			ftokens[replace.includedIdx] = []int{}
		}
	}
	self.tokens = make([]Token, len(ftokens[0]))
	for i, tkIdx := range ftokens[0] {
		self.tokens[i] = self._tokens[tkIdx]
	}
}
