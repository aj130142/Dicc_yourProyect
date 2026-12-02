package main

//go:embed noexiste.txt
var _ = 0

//dicc:key DOM.SUB.CORE.X
//dicc:desc Descripcion suficientemente larga
//dicc:asset noexiste.txt
func X() {}
