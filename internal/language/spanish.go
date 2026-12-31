package language

import (
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var spanish = Language{
	Code: "es", Name: "Español", English: "Spanish", Letter: 67 * time.Millisecond,
	Trial: "Sí, es un placer conocerle.",
	Registers: []Register{
		{ID: "polite", Prompt: "Use polite usted for the listener."},
		{ID: "casual", Prompt: "Use casual tú for the listener, never usted."},
	},
	Labels: Labels{
		Start: "Empezar", Continue: "Continuar", Hold: "Mantén pulsado para hablar", Opening: "Un momento", Release: "Suelta para traducir", Listening: "Escuchando", Waiting: "Traduciendo",
		Replay: "Repetir", Stop: "Parar", End: "Terminar",
		Settings: "Ajustes", Layout: "Disposición", Halves: "Dos mitades", Flip: "Girar", Phones: "Dos móviles", Manual: "Pulsar", Auto: "Auto", Swap: "Habló la otra persona", Own: "Usar mi voz", Talk: "Habla sin más", Languages: "Idiomas", ShowSpeed: "Mostrar velocidad", Done: "Listo",
		ShowBig: "Mostrar en grande", Saved: "Frases guardadas", Edit: "Editar", Add: "Añadir frase", Delete: "Eliminar", Example: "Ejemplo", Photo: "Traducir una foto",
		Examples: []string{"Tengo alergia a los cacahuetes. ¿Esto lleva?", "Lléveme al aeropuerto, por favor."},
		Usual:    []string{"Hable despacio, por favor.", "¿Cuánto cuesta esto?"},
		Names:    "Nombres", AddName: "Añadir nombre",
		Loading:   Loading{Recognition: "Cargando el reconocimiento de voz", Translation: "Cargando la traducción", Speech: "Cargando la voz", Waiting: "Esperando a que termine otro modelo", Left: "Quedan unos {s} s"},
		Speed:     Speed{Title: "Velocidad", Total: "Total", Heard: "Reconocido", Translated: "Traducido", Spoken: "Hablado", Connection: "Conexión", Microphone: "Micrófono", Typical: "Habitual", Slowest: "Más lento", Phrases: "Frases"},
		Intro:     "Pon el móvil entre los dos. Mantén pulsado tu lado mientras hablas.",
		IntroAuto: "Pon el móvil entre los dos y habla sin más.",
		IntroHost: "Cada uno usa su propio móvil.",
		IntroJoin: "Habla en español y escucha a la otra persona en español.",
		Scan:      "Escanea esto con el otro móvil.",
		Registers: map[string]string{"polite": "Formal", "casual": "Informal"},
		Notes: map[string]string{
			"away":         "El otro móvil se ha desconectado. Esperando a que vuelva.",
			"blank":        "No se ha encontrado texto. Acércate e inténtalo de nuevo.",
			"busy":         "Talk está ocupado. Inténtalo de nuevo en unos minutos.",
			"denied":       "Permite el micrófono en los ajustes del navegador y toca Empezar.",
			"ended":        "La conversación terminó porque nadie habló durante un rato.",
			"failed":       "No ha funcionado. Dilo otra vez, por favor.",
			"gone":         "Este enlace ha caducado. Pide uno nuevo.",
			"loading":      "Preparando",
			"microphone":   "No hay micrófono disponible. Cierra otras apps que lo usen y toca Empezar.",
			"numbers":      "Comprobad los números juntos",
			"offline":      "Sin conexión. Dilo otra vez, por favor.",
			"own":          "Cuando hayas hablado unos segundos, las traducciones imitarán tu voz. La copia se borra al terminar la conversación.",
			"paused":       "Toca Continuar para seguir.",
			"photo":        "No ha funcionado. Haz la foto otra vez, por favor.",
			"reconnecting": "Reconectando",
			"short":        "Mantén pulsado mientras hablas.",
			"silent":       "No se ha oído nada. Mantén pulsado tu lado y habla más alto.",
			"unready":      "El micrófono no estaba listo. Mantén pulsado hasta que el botón se ponga naranja y luego habla.",
			"words":        "Puede que no sea del todo exacto",
		},
	},
	Script: unicode.Latin,
	Digits: numbers.Spanish.Digits, Numbers: numbers.Spanish.Numbers, Speech: numbers.Spanish.Speech,
}
