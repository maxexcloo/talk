# Talk

Live conversation translator for phones, running on your own hardware with
[Radiance](https://codeberg.org/StillDeadcode/radiance). It hears each person,
shows captions as they speak and says the translation aloud. It speaks
Chinese, English, French, German, Japanese, Korean and Spanish.

One phone lies between two people. Each holds their side to talk, or in Auto
just talks; the translation appears and is spoken on the other side. Or each
uses their own phone, the second joining by a QR code. Each person can have
translations copy their own voice; the phone remembers only its owner's choice,
never the sound. A translation can fill the screen to show
someone, and phrases used often are saved on the phone, a tap from being said.
Names listed in Settings are heard and spelled as listed, and kept on the phone
too. The phone's owner can also photograph a menu or sign to read it in their
language. While Radiance
loads or switches models, the phone shows which one and about how long is left.
Conversations and photos live only in memory and go when they end.

## Usage

Talk needs a Radiance with speech recognition, translation and speech models.
Every setting is in [`config/talk.yaml`](config/talk.yaml), whose host is
`0.0.0.0` in a container, and the key is in the environment variable it names. Phones only allow the microphone over HTTPS.
Talk has no sign-in of its own, so keep it behind one, leaving only `/guest`
open: it serves the app and conversations in a room whose secret link the guest
holds.

```sh
docker run --publish 8788:8788 --env RADIANCE_API_KEY --volume ./config:/etc/talk:ro ghcr.io/maxexcloo/talk
```

For development, `mise run setup`, then `mise run dev` for the cluster's Radiance
or `mise run dev:fake` for canned replies. `go run ./cmd/fake-radiance --load 8s`
also pretends to load each model.

See the [open issues](https://github.com/maxexcloo/talk/issues) for what comes
next.

## Credits

[Mona Sans](https://github.com/github/mona-sans), under the SIL Open Font
License ([`NOTICE`](NOTICE)).
