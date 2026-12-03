package main

import _ "embed"

//go:embed assets/logo.txt
var _ = 0

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Descripción suficientemente larga para ALFA
//dicc:estado hecho
//dicc:fase beta
//dicc:nota primera nota de ALFA
//dicc:nota segunda nota de ALFA
//dicc:deps DOM.SUB.CORE.BETA
//dicc:asset assets/logo.txt
func ALFA() {}

//dicc:key DOM.SUB.CORE.BETA
//dicc:desc Descripción suficientemente larga para BETA
func BETA() {}

type Tipo struct{}

//dicc:key DOM.SUB.CORE.GAMMA
//dicc:desc Descripción suficientemente larga para GAMMA
func (t Tipo) GAMMA() {}

const (
	//dicc:key DOM.SUB.CORE.DELTA
	//dicc:desc Descripción suficientemente larga para DELTA
	DELTA = 1
)

type Estructura struct {
	//dicc:key DOM.SUB.CORE.EPSILON
	//dicc:desc Descripción suficientemente larga para EPSILON
	Campo int
}

type Interfaz interface {
	//dicc:key DOM.SUB.CORE.ZETA
	//dicc:desc Descripción suficientemente larga para ZETA
	Metodo()
}
