# Change 0019: Opening screen and account

Goal: open the app on a striking animated picture, "Pantry Radar", before Placard, and let people
see who is signed in and sign out.
Specs concerned: ui.md, access.md. Decisions: ADR 0019 (exception to ADR 0006), ADR 0020.

Acceptance criteria:
1. Opening the app shows the picture full screen, on 390 px wide phones and on wide screens.
2. It shows after each sign-in, and once per opening of the tab or installed app when already signed
   in: not on the sign-in screen, on a reload, nor after "Se déconnecter".
3. It moves (reveal from the shop to the price, radar sweep, bar) and fades out, within 3 seconds.
4. A tap, a click or any key skips it. The button has a name for screen readers.
5. If the picture is not there after 1 second, the app shows without it.
6. The app loads its data behind it. With reduced motion, the picture is still.
7. A header, on every screen once signed in, shows the name and email of the person; the email alone
   without a name. It stays visible while scrolling and covers nothing.
8. The name follows the OpenID provider at each sign-in, for existing accounts too.
9. "Se déconnecter" ends the session of this browser and shows the sign-in screen, even offline.

Out of scope: ending the session at Cloudflare or on other devices, a photo, editing the profile, renaming the app (still "Placard"), its icon, the manifest, other screens.
