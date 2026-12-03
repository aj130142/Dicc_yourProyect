package main

//go:embed assets/logo.txt
var _ = 0

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Descripción con "comillas", barra \ y tab	fin
//dicc:estado hecho
//dicc:nota primera nota
//dicc:nota segunda nota
//dicc:deps DOM.SUB.CORE.BETA
//dicc:asset assets/logo.txt
func ALFA() {}

//dicc:key DOM.SUB.CORE.BETA
//dicc:desc Beta
func BETA() {}

//dicc:key DOM.SUB.CORE.GAMMA
//dicc:desc Gamma
//dicc:estado en progreso
//dicc:var v Una variable
func GAMMA() {}
