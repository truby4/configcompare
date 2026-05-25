package main

import (
	"path/filepath"
	"testing"
)

func TestCompareFilesLength(t *testing.T) {
	path1 := filepath.Join("testdata", "config1.dat")
	path2 := filepath.Join("testdata", "config2.dat")

	dataA, err := parseFile(path1)
	if err != nil {
		t.Fatalf("parseFile returned error: %v", err)
	}

	t.Logf("DataA has a length of %d", len(dataA))

	dataB, err := parseFile(path2)
	if err != nil {
		t.Fatalf("parseFile returned error: %v", err)
	}

	t.Logf("DataB has a length of %d", len(dataB))

	resultsA, resultsB := compareFiles(dataA, dataB)

	if len(resultsA) != len(resultsB) {
		t.Fatalf("resultsA (%d) and resultsB (%d) are different lengths", len(resultsA), len(resultsB))
	} else {
		t.Logf("ResultsA and ResultsB are both %d in length.", len(resultsA))
	}

}

func TestCompareFilesMissing(t *testing.T) {
	path1 := filepath.Join("testdata", "config3.dat")
	path2 := filepath.Join("testdata", "config4.dat")

	dataA, err := parseFile(path1)
	if err != nil {
		t.Fatalf("parseFile returned error: %v", err)
	}

	dataB, err := parseFile(path2)
	if err != nil {
		t.Fatalf("parseFile returned error: %v", err)
	}

	resultsA, resultsB := compareFiles(dataA, dataB)

	if resultsB["20,0,1,6,1,0"].Value != "" {
		t.Logf("ResultsB should have a missing value")
	}

	if !resultsB["20,0,1,6,1,0"].IsDiff {
		t.Logf("ResultsB should be IsDiff true")
	}

	if !resultsA["20,0,1,4,1,0"].IsDiff && !resultsB["20,0,1,4,1,0"].IsDiff {
		t.Logf("ResultsA and ResultsB [20,0,1,4,1,0] should be IsDiff true")
	}
}
