# Spec: Screens

One bar at the top leads to every screen. French, phone first, 390 px wide without side scroll.
Only Plan du magasin needs a wider screen, to rearrange.

- **Width**: under 1024 px, one column. From 1024 px, the content takes the whole window, up to 1920 px, then stays
  centred. Sentences, buttons and fields do not stretch with it. Lists are in as many columns of 320 px at least as fit, read
  row by row. The order of reading and of the keyboard is the one of the phone. Each screen shares the width out:
  - Placard: the sentence and its buttons on one row, then the cards side by side, 256 px wide at least, with smaller jars (56 px
    wide instead of 80);
  - Liste: adding and copying on the left, the entries on the right;
  - Habitudes: the months beside "Où part l'argent", then the families;
  - Famille: the family, its actions, settings and products on the left; its purchases and price on the right;
  - Ranger: the batch in two columns;
  - Administration: the two ways in side by side, then the shops, then the history;
  - Files uploaded: a file per row; then the receipts on the left, the one chosen on the right;
  - Tickets: the title beside the search, the rail over the whole width, then the list or the results;
  - Ticket: the receipt as printed on the left; its text, PDF, source and mails on the right;
  - Guide: the contents stay in view on the left; most drawings stand beside their text;
  - Avant de commander, one label at a time in Ranger, Collecte and the sign-in stay in one narrow column. Plan always
    takes the whole window.

- **Words**: one per level, the same on every screen: "rayon", "famille" (what runs out, a jar), "produit" (what is bought, a box,
  with its price), "libellé" (as printed on the receipts).
- **Icons of the levels**: shelves for "rayon", a jar for "famille", a box for "produit", a tag for "libellé", as lines in the
  main colour. One stands before a title, a field or a name that designates a level, on every screen, and before the
  counts in the panel of the map. Not in a sentence, a message or a button, nor on each row of a list whose title has it, nor
  in the native lists, which hold text only. "Sans rayon" and the crates of the reserve have none: they are not
  aisles. Where the word is not written, a screen reader still gets it ("Rayon Crémerie").
- **Look**: Geist, served by the app; thin borders, cards, a dotted ground behind the title. The app is dark,
  whatever the system asks for. A button of the bar switches to light and back; this browser remembers
  it, also after a sign-out. The bar of the browser follows. The font and every colour of both themes are in
  `web/src/theme.css`. The installed app takes its colours from the dark theme.
- **Opening screen**: a full-screen picture, "Pantry Radar", above the app, which loads its data behind
  it. It appears from the shop down to the price, under a radar sweep, while a bar fills with time; then
  it fades out, within 3 seconds in all. A tap or any key skips it. It shows when someone enters the
  app: after each sign-in, and once per opening of the tab or of the installed app when already signed in.
  Not on the sign-in screen, on a reload nor after "Se déconnecter". A picture not there after
  1 second is given up. With reduced motion, it is still.
- **Bar**: on every screen, it stays at the top while scrolling. It shows the icon, "Pantry Radar", the version, the menu, the
  button of the theme, then the initial, the name and the email of the person signed in, or the email
  alone without a name, cut when too long (the initial only from 1024 to 1280 px wide), and "Se déconnecter", which leads to the sign-in screen, even
  without the server.
  - The menu: Placard, Liste, Habitudes, Plan, then Administration, which only unfolds "Sources de données"
    (the screen Administration) and "Tous les tickets" (Tickets), and Guide. The entry of the current screen is marked,
    also from Famille, Collecte, the files uploaded and Ticket. Choosing, a click elsewhere or Escape folds it.
  - Under 1024 px wide, a "Menu" button opens a panel with the menu, all unfolded, the person signed in and
    "Se déconnecter". It closes the same way.
  - The version, small and muted, is the one of the web app this browser runs: "v1.0.3", "v1.0.3-dev" when built with
    changes not committed, "dev" when the build did not know it.
  - Signed out: the icon, the title, the version, the theme and "Se connecter", which does the same as the button of the page.
    The demo, which asks for a password, does not have it in the bar.
- **Placard** (`/`): a sentence naming what runs out, in the main colour; buttons to the review and to the labels
  to sort when there are some; a card of jars per aisle, else per department (pantry.md), in alphabetical order, "Sans
  rayon" last, three to a shelf, what runs out first, then those without rhythm, which say so; in
  a list, whatever their department, those that left the habits; the number of unreadable mails, as a link to
  Administration. A label on each jar gives the number of products followed in the family, if any. A tap
  on it, the mouse over it or the keyboard focus opens a tip with their names, the usual one first. One
  tip is open at a time; a second tap, a tap elsewhere or Escape closes it. The rest of the jar opens
  Famille.
- **Avant de commander** (`/revue`): one card at a time. Right or "J'en prends", left or
  "J'en ai encore". A card leaves once its answer is saved. With two products or more, "Produit à
  recommander", under the card, selects the one to take, the usual one at first; the card is then
  smaller. A long choice scrolls in its own area, and the two answers stay on screen.
- **Liste** (`/liste`): add by name, check, remove, copy as text. Each entry shows a product.
- **Habitudes** (`/habitudes`): overview, then every family with its rhythm. "Où part l'argent" (insights.md) gives the total, a bar
  for each of the five largest places, then the others in one line, "Autres rayons", with their number and sum, which
  unfolds them. A place unfolds its families, the largest first, each a link to Famille, then "Libellés à ranger", a link to
  Ranger, and "Libellés ignorés". Several can be open at once.
- **Famille** (`/habitudes/:id`), from the family down: that it is a family, with its aisle, else its department, as in
  Placard; its name, rhythm, trend, signals, kind, name to change and duration; its products with their labels; then
  the purchases of 12 months and the price of one product. "Retour" goes to the screen one comes from, else to Habitudes.
  With two products or more, "Produit à
  recommander" selects the one the list asks for, else the usual one; "Il n'y en a plus" puts the
  item on the list with the product selected, or changes the one asked for. "Refaire" sends the labels of a
  product, or one of them, back to Ranger, which opens on it. Under each label, a line per shop gives its
  purchases and opens its last receipt. "Achats et prix du produit", above
  the purchases and the price, selects the product both are about, the usual one at first, whatever the
  list asks for; it changes nothing else. With a single product, its name stands there. Its two charts:
  - purchases: a bar per shopping day, at its date, as high as its quantity, from zero. Without any in 12
    months, a sentence gives the date of the last one;
  - price: steps from one purchase to the next, a point on each up to 40 purchases, the lowest and the
    highest written unless the price never changed. The scale has round values, does not start at zero
    and spans 10 % of the price at least;
  - both have a grid. Its vertical lines are the starts of months; for prices, Mondays under 2 months of
    history, quarters beyond 18 months, both ends under 2 weeks. Seven dates at most are written, the
    year under the first one and each time it changes;
  - touch, mouse or arrow keys select a day: a marker, and its date and values above the plot. "Voir le
    détail" unfolds the same as a list, newest first;
  - they load when the screen opens, their place kept. If they cannot, a sentence says so and the list
    stays.
- **Ranger** (`/ranger`): with two ready labels or more (both names suggested), a batch of all of them,
  ticked: those with a word or a family to check first, told on their row, then the others, the most bought first. Each row shows the label and its shops, then the product and the family
  suggested, each under its own title and marked when it would be created; it opens to correct its names or to ignore it. One button, always in
  sight, sorts all the ticked rows at once. An unticked row is in no more batch until the screen is left. A refresh keeps
  the rows, ticks and corrections; only what was sorted meanwhile leaves.
  Otherwise, by choice, or for the label "Refaire" asks for, one label at a time, with its product and
  family already filled in: one tap sorts it. After each tap, "Annuler" sends its labels back.
  The screen tells the words and the family to check, the latter until a person types one, and whether a product is created or joined. The products
  already followed fill both fields when tapped, without sorting. What a person typed survives a
  refresh. The ignored labels are at the bottom, with "Refaire".
- **Plan du magasin** (`/plan`), "Plan" in the menu: the shop, its aisles side by side.
  - The shop: aisles in columns, each with its name and its number of families at its top, then its families, by
    name. The products stand on shelves as boxes, all alike, in the colour of the jar of their family, whose name then
    theirs are under them, and a dashed line around each family. A jar is a whole family, so there is none here: the map does not tell the stock. Families that left the habits
    are faded. An aisle keeps its place: at most, it slides down its column. The last column is always free.
  - The reserve, beside it, tells how many families are to place: a crate per department with those nobody placed,
    "Sans rayon" last, in as many columns as it takes to show everything as large as the window allows. When the window changes shape, the crates and the view
    follow. It is not there when everything is placed. Without any aisle, a sentence tells how to start.
  - The name of an aisle and the one of a family follow their icon. A product has none: its box is enough.
  - From afar, only aisles and crates have their name, in full and never over a product; closer, the families, then
    the products. "Tout voir" shows everything. The background moves the map, the wheel zooms.
  - Sizes of the text. Beside the map, one for everything, fields and buttons included (14 px, 16 under 1024 px), and a larger
    one for the name of what is selected. On the map, one for aisles and crates, and one for families, products and counts;
    only a name too long for its place is smaller. "Le magasin", "La réserve" and "Place libre" keep their size on
    screen at every distance.
  - "Chercher sur le plan" lists every aisle, crate, family and product, and brings the one chosen into view.
    What is selected is told from the widest level: its aisle, its family, then itself, each with its icon, and a link
    to Famille. A product then shows its labels, as printed, loaded when it is selected.
  - Dragging: a product onto a family joins it; onto an aisle, beside its families, it makes a new family
    there. A family or a crate goes to an aisle, or makes a new one on a free place of the shop. An aisle moves
    to another place. Meanwhile, the place that receives is lit and a sentence says what would happen. A
    drop elsewhere changes nothing.
  - A new family or aisle asks for its name, suggested. One already used is refused, with where the family is.
  - The panel does every move without dragging, with the keyboard. It also adds an aisle, deletes an empty one, and renames
    an aisle, a family or a product. A name already used is refused under its field, with where what has it is. Under the name of
    a product, a sentence says that its quantity counts in the stock.
  - "Mettre en rayon", with the number of families that have a proposal (pantry.md), shows the shop as it would be. Without any, the
    button is disabled and a sentence tells why. Meanwhile nothing can be dragged or selected.
    - On the map, new aisles and the families that come in are dashed in cobalt, "nouveau" is beside the name of the aisle, and what does not change is faded.
    - The panel gives the families to check, with the aisle the receipt tells, then every aisle that would receive something, folded, with
      its number of families and "nouveau", then those to place by hand. A box leaves out a family or a whole aisle, a list
      gives another aisle to a family. Everything is ticked at first. The map and the count of the button follow.
    - One button places it all. When it is refused, nothing is written, the family or aisle is named, and the choices stay.
      "Quitter" writes nothing. Choices are forgotten when the proposal is closed.
    - "Annuler" sends the families back to the reserve and deletes the aisles created, but those where someone placed something else.
  - "Annuler" undoes the last move. What left the list with it does not come back.
  - Under 1024 px wide, the map is read only: one finger moves it, two zoom, a tap selects. The reserve is
    under the shop, the panel under the map.
- **Administration** (`/administration`), "Sources de données" in the menu, where the purchases come from:
  - "Alimenter", two cards. "Par mail": the address to forward receipts to, the age limit when there is one, the button that collects, which
    waits while a collection runs, the outcome of the last collection or that one is running, the number of unreadable mails; the
    variables to set when there is no mailbox. "Par fichier": the button that chooses files, a zone to drop
    them on from 1024 px wide, and the formats known. Choosing files opens the upload;
  - "Enseignes", a card per shop: Super U, the three of Carrefour apart, Le Fourgon. Each has the ways in of its receipts, the usual one when it has
    none ("Mail automatique", "Mail transféré", "Fichier déposé"), their number, the date of the last one and
    its unreadable mails. It opens Tickets on this shop;
  - "Dernières alimentations": the last 20 collections and uploads together, each with the icon of its way in;
  - a link to all the receipts;
  - with a mailbox, a box, "Forcer l'acceptation sans DMARC", for the next collection only: once ticked, the card of the mails says so.
    It is ticked and locked when `ACCEPT_WITHOUT_DMARC=1`.

  "Réinitialiser", under "Repartir de zéro", forgets all that was sorted and arranged (receipts.md). It asks first, with the
  number of families, products and aisles, what goes and what stays; the keyboard starts on "Annuler". It then leads to
  Ranger. It cannot be undone.
- **Files uploaded** (`/administration/fichiers`), two steps (receipts.md). Without file, it asks for some.
  - "Analyse": each file with its name, its size, its state ("Prêt", "Déjà chargé", "À écarter", "Format inconnu"), and what was read or why it
    was not. Files can be added. Nothing is loaded yet, and leaving forgets everything.
  - "Validation": the files that are ready, all ticked. The one chosen shows its number, date, lines, quantities, prices, total,
    whether it replaces an invalidated receipt, and how many labels are new. Nothing can be corrected. "Charger" loads those ticked. A running
    collection is told, and nothing is loaded.
  - At the end: what was loaded, a link to each receipt, what was not and why, and a button to Ranger for the new labels.
- **Collecte** (`/administration/collectes/:id`): date, result, origin, duration, and the five steps
  on a line, with their state, counts and duration. An upload has neither the opening of the mailbox nor the search. The reason of a failure is shown as received.
- **Tickets** (`/administration/tickets`), "Tous les tickets" in the menu: number of receipts, total of those that count, date of
  the first. Opened from a shop in Administration (`?enseigne=`), it only has this shop, its unreadable mails, and a link to
  every shop instead of the search and of "Relire tous les tickets". "Chercher un achat" finds purchases by their words (receipts.md) while typing, from two
  characters. The results take the place of what follows, and stay when coming back from one of them
  with the browser: number of purchases and total, then a block per jar, a link to Famille; one for the labels
  to sort, each a link to Ranger; one for the ignored ones. Each label unfolds its purchases, with
  their shop, which open their receipt. An invalidated one is crossed out. Without search:
  - the origin has two signs, those of the cards of Administration. The shop is a colour, one per retailer, with letters that
    also tell the banner ("CM"), "?" when it is not known. The way in is an icon without colour. Words
    always go with them, seen or read by a screen reader;
  - the rail: a strip of paper per receipt, oldest first, by month, opened on the newest. It hangs from a clip with the
    letters and the colour of its shop, and has this colour. Its
    length is its total, its slices are its places (receipts.md): the aisles of the map, whatever the shop. An invalidated one is hatched and crossed
    out, under the same clip. A strip opens its receipt; the arrow keys go from one to the next. Above, the receipt pointed at: shop, date,
    way in, total. Under, a key of the shops and ways in that these receipts have;
  - the choice of an aisle, or of a department where nobody drew one, among those of the receipts shown, by name, "Sans rayon" left out. It highlights its slices in yellow, turns the others grey, clips excepted, and gives its total on the receipts that count;
  - the list, newest first, with the mark of the shop, the icon of the way in, the shop and its banner ("Carrefour Market"), and those
    that could not be read again;
  - "Relire tous les tickets", after confirmation, starts the collection that does it (receipts.md) and opens it.
    It waits while a collection runs, and is replaced by the variables to set without mailbox;
  - the unreadable mails, by reason, the most frequent first: how many, the reason in plain words and what to do.
    Each group unfolds its mails, newest first: subject, date, what is at fault (the line, the two sums or counts that differ, the
    verdicts of Gmail), source, reason as received, identifier, files kept.
- **Ticket** (`/administration/tickets/:number`): the receipt as printed, the text extracted from
  its PDF to compare with, the PDF, its number, its source (shop with its banner, and who sent it or that it was uploaded), its readings and its mails with their files. A
  button invalidates it, after confirmation. What is missing is told, and so is the reason when the last
  reading failed.
- **Guide** (`/guide`), "Comment ça marche": a drawing of the hierarchy, from an aisle to a line of a receipt, then how to
  sort the labels, how the app knows what to buy again, the list, Habitudes, the map and Administration, each with a link to its screen. Three
  parts are drawn too, with invented data. Habitudes: the months, the aisles, the rhythm, the page of a family. The map: its
  parts, what shows at each distance, each move with what receives it. Administration: the ways in, the steps of a collection, the two steps of an upload, the
  strips of the receipts, one invalidated then read again. The page asks nothing to the server. A rule that changes there changes here too.
- While a collection runs, Administration and Collecte refresh every second. When it
  ends, every screen is refreshed.
- A failed request is told, with a way to try again. A failed write leaves the screen as it was.
