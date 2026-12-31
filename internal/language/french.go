package language

import (
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var french = Language{
	Code: "fr", Name: "Français", English: "French", Letter: 57 * time.Millisecond,
	Trial: "Oui, je suis ravi de vous rencontrer.",
	Registers: []Register{
		{ID: "polite", Prompt: "Use polite vous for the listener."},
		{ID: "casual", Prompt: "Use casual tu for the listener, and vous only for several."},
	},
	Labels: Labels{
		Start: "Démarrer", Continue: "Continuer", Hold: "Maintenir pour parler", Opening: "Un instant", Release: "Relâcher pour traduire", Listening: "Écoute", Waiting: "Traduction",
		Replay: "Réécouter", Stop: "Arrêter", End: "Terminer",
		Settings: "Réglages", Layout: "Disposition", Halves: "Deux moitiés", Flip: "Pivoter", Phones: "Deux téléphones", Manual: "Maintenir", Auto: "Auto", Swap: "C’est l’autre personne qui a parlé", Own: "Ma voix", Talk: "Parlez simplement", Languages: "Langues", ShowSpeed: "Afficher la vitesse", Done: "OK",
		ShowBig: "Afficher en grand", Saved: "Phrases enregistrées", Edit: "Modifier", Add: "Ajouter une phrase", Delete: "Supprimer", Example: "Exemple", Photo: "Traduire une photo",
		Examples: []string{"Je suis allergique aux cacahuètes. Est-ce qu’il y en a dedans ?", "Emmenez-moi à l’aéroport, s’il vous plaît."},
		Usual:    []string{"Parlez lentement, s’il vous plaît.", "Combien ça coûte ?"},
		Names:    "Noms", AddName: "Ajouter un nom",
		Loading:   Loading{Recognition: "Chargement de la reconnaissance vocale", Translation: "Chargement de la traduction", Speech: "Chargement de la voix", Waiting: "En attente d’un autre modèle", Left: "Encore {s} s environ"},
		Speed:     Speed{Title: "Vitesse", Total: "Total", Heard: "Reconnu", Translated: "Traduit", Spoken: "Prononcé", Connection: "Connexion", Microphone: "Micro", Typical: "Habituel", Slowest: "Le plus lent", Phrases: "Phrases"},
		Intro:     "Posez le téléphone à plat entre vous. Maintenez votre côté en parlant.",
		IntroAuto: "Posez le téléphone à plat entre vous et parlez simplement.",
		IntroHost: "Chacun utilise son propre téléphone.",
		IntroJoin: "Parlez français et écoutez l’autre personne en français.",
		Scan:      "Scannez ceci avec l’autre téléphone.",
		Registers: map[string]string{"polite": "Poli", "casual": "Familier"},
		Notes: map[string]string{
			"away":         "L’autre téléphone s’est déconnecté. En attente de son retour.",
			"blank":        "Aucun texte trouvé. Rapprochez-vous et réessayez.",
			"busy":         "Talk est occupé. Réessayez dans quelques minutes.",
			"denied":       "Autorisez le micro dans les réglages du navigateur, puis touchez Démarrer.",
			"ended":        "La conversation s’est terminée, car personne n’a parlé pendant un moment.",
			"failed":       "Cela n’a pas marché. Répétez, s’il vous plaît.",
			"gone":         "Ce lien a expiré. Demandez-en un nouveau.",
			"loading":      "Préparation",
			"microphone":   "Aucun micro disponible. Fermez les autres applis qui l’utilisent, puis touchez Démarrer.",
			"numbers":      "Vérifiez les chiffres ensemble",
			"offline":      "Pas de connexion. Répétez, s’il vous plaît.",
			"own":          "Après quelques secondes de parole, les traductions imiteront votre voix. La copie est supprimée à la fin de la conversation.",
			"paused":       "Touchez Continuer pour reprendre.",
			"photo":        "Cela n’a pas marché. Reprenez la photo, s’il vous plaît.",
			"reconnecting": "Reconnexion",
			"short":        "Maintenez appuyé pendant que vous parlez.",
			"silent":       "Rien n’a été entendu. Maintenez votre côté et parlez plus fort.",
			"unready":      "Le micro n’était pas prêt. Maintenez appuyé jusqu’à ce que le bouton devienne orange, puis parlez.",
			"words":        "Ce n’est peut-être pas tout à fait exact",
		},
	},
	Script: unicode.Latin,
	Digits: numbers.French.Digits, Numbers: numbers.French.Numbers, Speech: numbers.French.Speech,
}
