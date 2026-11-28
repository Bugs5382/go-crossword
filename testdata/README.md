# Test data

`words.txt` is a small word list made by hand for the unit tests: ordinary
English words of three to five letters, one per line, upper or lower case.
It holds the words of a few known fills (a 3x3, a 4x4 and a 5x5 word square and
a 5x5 grid with two black corners) mixed with unrelated words, so the solver has
choices to make. No existing word list was copied.

The tests that need a large list are optional; see `realwords_test.go`.
