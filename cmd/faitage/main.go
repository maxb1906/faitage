// Commande faitage : audit en lecture seule d'un tenant Microsoft 365 / Entra ID.
package main

import (
	"github.com/maxb1906/faitage"
	"github.com/maxb1906/socle/v2/app"
)

func main() { app.Main(faitage.Tool()) }
