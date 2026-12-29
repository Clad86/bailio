// Package polices : les écritures des documents, sous licence SIL OFL (textes dans ce dossier).
package polices

import _ "embed"

// Texte : PT Sans, chiffres et accents lisibles à l'impression.
//
//go:embed PTSans-Regular.ttf
var Texte []byte

// Gras : PT Sans.
//
//go:embed PTSans-Bold.ttf
var Gras []byte

// Signature : Allura, manuscrite, quand aucune image de signature n'est fournie.
//
//go:embed Allura-Regular.ttf
var Signature []byte
