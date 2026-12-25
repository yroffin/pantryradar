import type { Details, Why } from './screens/unread'
import { familiesOf, find, type Piece, type Plan, type Target } from './screens/plan'
import type { Banner, Channel, LabelSource, Receipt, ReceiptLine, Refusal, Retailer, Scan, ScanStep, SourceKind } from './api/client'

// Every text on screen lives here, in French. Code stays in English (ADR 0006).

const euros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR' })
const roundEuros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR', maximumFractionDigits: 0 })
export const decimal = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
const shortDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', timeZone: 'UTC' })
const longDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })
const parisDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', timeZone: 'Europe/Paris' })
const parisTime = new Intl.DateTimeFormat('fr-FR', { hour: '2-digit', minute: '2-digit', timeZone: 'Europe/Paris' })
const parisLongDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'Europe/Paris' })
const parisMonth = new Intl.DateTimeFormat('fr-FR', { month: 'short', year: 'numeric', timeZone: 'Europe/Paris' })
const kilos = new Intl.NumberFormat('fr-FR', { minimumFractionDigits: 3 })
const month = new Intl.DateTimeFormat('fr-FR', { month: 'short', timeZone: 'UTC' })

const axisDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'short', timeZone: 'UTC' })
const signedMoney = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR', signDisplay: 'always' })
const signedPercent = new Intl.NumberFormat('fr-FR', { style: 'percent', maximumFractionDigits: 1, signDisplay: 'exceptZero' })

const refusals: Record<Refusal, string> = {
  unknown: 'ce libellé n’est plus sur vos tickets.',
  sorted: 'ce libellé vient d’être rangé ou ignoré.',
  name: 'il manque un nom, ou il est trop long.',
  family: 'ce nouveau produit a deux familles différentes dans ce lot.',
}

/** Why a mail gave no receipt, and what to do. */
const unread: Record<Why, { title: string; advice: string }> = {
  signedOnly: {
    title: 'Signé par l’enseigne, sans verdict DMARC',
    advice: 'Gmail ne donne pas ce verdict quand l’enseigne n’a pas publié de règle DMARC, ce qui arrive sur d’anciens mails. Pour les accepter, cochez « Forcer l’acceptation sans DMARC » dans Administration, puis lancez la collecte. ACCEPT_WITHOUT_DMARC=1 au démarrage du serveur les accepte toujours.',
  },
  sender: { title: 'Expéditeur non confirmé', advice: 'Gmail n’a pas confirmé que ce mail vient bien de son expéditeur : ce peut être un faux. Il reste refusé.' },
  unchecked: { title: 'Mail non contrôlé par Gmail', advice: 'Rien ne prouve qui l’a envoyé. Transférez le ticket depuis une adresse du foyer.' },
  stranger: { title: 'Expéditeur inconnu', advice: 'L’expéditeur n’est ni une enseigne connue, ni une adresse de ALLOWED_EMAILS.' },
  noReceipt: { title: 'Aucun ticket joint', advice: 'Le mail ne contient pas de ticket de caisse en PDF. Il n’y a rien à importer.' },
  format: { title: 'Ticket d’un format inconnu', advice: 'Le lecteur ne connaît pas cette présentation, ou pas cette enseigne. Il faut faire évoluer l’application.' },
  several: { title: 'Plusieurs tickets dans un mail', advice: 'Renvoyez un mail par ticket.' },
  line: { title: 'Ligne que le lecteur ne comprend pas', advice: 'Une remise, un retour ou une présentation nouvelle, par exemple. Il faut faire évoluer l’application.' },
  sum: { title: 'La somme ne tombe pas juste', advice: 'Une ligne a été mal lue ou manque. Comparez le texte au PDF.' },
  count: { title: 'Le nombre d’articles ne tombe pas juste', advice: 'Une ligne a été mal lue ou manque. Comparez le texte au PDF.' },
  notSale: { title: 'Pas une vente', advice: 'Ce document n’est pas un ticket d’achat. Il n’y a rien à importer.' },
  incomplete: { title: 'Ticket incomplet', advice: 'Le total, la date ou les articles sont introuvables dans le texte. Comparez-le au PDF.' },
  deposit: { title: 'Consigne', advice: 'Le lecteur ne connaît pas encore les consignes. Il faut faire évoluer l’application.' },
  file: { title: 'Fichier illisible', advice: 'Le fichier est abîmé, trop gros ou d’un type inattendu.' },
  other: { title: 'Autre raison', advice: 'Le message ci-dessous vient du serveur.' },
}
const verdicts: Record<string, string> = { pass: 'valide', fail: 'en échec', none: 'absent', other: 'valide pour un autre domaine' }
const fileSize = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
const verdict = (found: string) => verdicts[found] ?? found

/** As printed: the app puts the name of the shop before it. */
const invoiceNumber = (number: string) => number.replace(/^lefourgon-/, '')

/** French plural: 0 and 1 are singular. */
export const plural = (n: number, one: string, many: string) => `${n} ${Math.abs(n) < 2 ? one : many}`

export const money = (cents: number) => euros.format(cents / 100)
export const about = (cents: number) => roundEuros.format(cents / 100)
export const day = (iso: string) => shortDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
export const dayWithYear = (iso: string) => longDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
/** For the axis of a chart: 12 janv. */
export const shortDate = (iso: string) => axisDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
export const monthLabel = (iso: string) => monthName(iso.slice(0, 7))
export const monthName = (yearMonth: string) => month.format(new Date(`${yearMonth}-01T00:00:00Z`))

/** Shops print departments in capitals, and some print none. The household types its aisles in lower case. */
export const department = (name: string): string => name === '' ? t.pantry.noDepartment : name.charAt(0).toLocaleUpperCase('fr') + name.slice(1).toLocaleLowerCase('fr')

/** A duration in the unit people would use. */
export function duration(days: number): string {
  const n = Math.max(1, Math.round(days))
  if (n < 14) return plural(n, 'jour', 'jours')
  if (n < 60) return `${Math.round(n / 7)} semaines`
  return `${Math.round(n / 30)} mois`
}

/** How often: tous les 5 jours, toutes les 3 semaines. */
export function every(days: number): string {
  const time = duration(days)
  if (time === '1 jour') return 'tous les jours'
  return `${time.endsWith('semaines') ? 'toutes' : 'tous'} les ${time}`
}

/** Names listed as in speech: a, b et c. */
export const enumerate = (names: string[]) => new Intl.ListFormat('fr', { type: 'conjunction' }).format(names)

export const t = {
  appName: 'Pantry Radar',
  version: (version: string) => (version === 'dev' ? version : `v${version}`),
  menu: {
    title: 'Menu', pantry: 'Placard', list: 'Liste', habits: 'Habitudes', plan: 'Plan',
    admin: 'Administration', collect: 'Sources de données', receipts: 'Tous les tickets', guide: 'Guide',
  },
  loading: 'Chargement',
  splash: { skip: 'Passer l’écran d’ouverture' },
  retry: 'Réessayer',
  offline: 'Impossible de joindre le serveur. Vérifiez la connexion, puis réessayez.',
  actionFailed: 'L’action n’a pas été enregistrée. Réessayez.',
  back: 'Retour',
  login: {
    title: 'Ce qu’il reste dans le placard',
    text: 'Vos tickets de caisse disent ce que vous achetez, et quand il faudra en racheter.',
    signIn: 'Se connecter',
    demoPassword: 'Mot de passe de démonstration',
    demo: 'Ouvrir la démonstration',
    failed: 'La connexion a échoué. Recommencez.',
    refused: 'Ce compte n’est pas autorisé. Ajoutez son adresse à ALLOWED_EMAILS, puis redémarrez le serveur.',
    pending: 'Connexion en cours',
  },
  account: { signOut: 'Se déconnecter', toLight: 'Passer au thème clair', toDark: 'Passer au thème sombre' },
  pantry: {
    allGood: 'Rien ne manque pour l’instant',
    missingLead: 'Bientôt fini :',
    missing: (names: string[], more: number) =>
      more > 0
        ? `${names.join(', ')} et ${plural(more, 'autre', 'autres')}`
        : enumerate(names),
    review: (n: number) => `Vérifier ${plural(n, 'famille', 'familles')}`,
    sort: (n: number) => `Ranger ${plural(n, 'libellé', 'libellés')} de ticket`,
    noDepartment: 'Sans rayon',
    noRhythm: 'rythme inconnu',
    forgotten: 'Plus dans vos habitudes',
    empty: 'Le placard est vide',
    emptyText: 'Collectez vos tickets de caisse depuis Administration, puis rangez leurs libellés : le placard se remplit tout seul.',
    followed: (n: number) => plural(n, 'produit suivi', 'produits suivis'),
    followedIn: (family: string, n: number) => `${family} : ${plural(n, 'produit suivi', 'produits suivis')}`,
    ranOut: 'fini',
    left: (days: number) => duration(days),
    onList: 'sur la liste',
    toBuy: 'à racheter',
  },
  scans: {
    title: 'Sources de données',
    text: 'D’où viennent vos achats, et comment ils entrent dans l’application.',
    feed: 'Alimenter',
    byMail: 'Par mail',
    byMailText: 'Les tickets reçus dans votre boîte mail, sans rien y modifier.',
    /** Before the address to send them to. */
    forwardTo: 'Super U les envoie. Ceux de Carrefour se transfèrent à',
    byFile: 'Par fichier',
    byFileText: 'Le format est reconnu tout seul. Rien n’est chargé avant votre accord.',
    shops: 'Enseignes',
    came: (retailer: Retailer, n: number) => (retailer === 'fourgon' ? plural(n, 'facture', 'factures') : plural(n, 'ticket', 'tickets')),
    last: (iso: string) => (iso ? `Dernier achat le ${parisLongDay.format(new Date(iso))}` : 'Rien pour l’instant'),
    unreadable: (n: number) => plural(n, 'mail illisible', 'mails illisibles'),
    limit: (days: number) => (days === 1 ? 'Limité aux tickets du dernier jour.' : `Limité aux tickets des ${days} derniers jours.`),
    start: 'Chercher les tickets',
    withoutDmarc: 'Forcer l’acceptation sans DMARC',
    withoutDmarcText: 'Pour cette collecte seulement : prend aussi les anciens mails de l’enseigne que Gmail n’a pas vérifiés par DMARC, si leur signature est valide.',
    withoutDmarcOn: 'Prochaine collecte sans DMARC.',
    withoutDmarcSet: 'Le réglage du serveur les accepte déjà à chaque collecte.',
    noMailbox: 'Aucune boîte mail n’est configurée. Renseignez IMAP_USER et IMAP_PASSWORD, puis redémarrez le serveur.',
    busy: 'Une collecte est déjà en cours. Ses tickets arriveront tout seuls.',
    unreadableMails: (n: number) => plural(n, 'ticket n’a pas pu être lu', 'tickets n’ont pas pu être lus'),
    history: 'Dernières alimentations',
    date: (iso: string) => {
      const at = new Date(iso)
      return `${parisDay.format(at)} à ${parisTime.format(at)}`
    },
    duration: (ms: number) => {
      const seconds = Math.floor(ms / 1000)
      if (seconds < 1) return 'moins d’une seconde'
      if (seconds < 60) return plural(seconds, 'seconde', 'secondes')
      const rest = seconds % 60
      return plural(Math.floor(seconds / 60), 'minute', 'minutes') + (rest ? ` ${plural(rest, 'seconde', 'secondes')}` : '')
    },
    status: { running: 'En cours', done: 'Réussie', incomplete: 'Incomplète', failed: 'Échouée' },
    origin: { app: 'depuis l’application', schedule: 'automatique', upload: 'fichiers déposés' },
    /** For a screen reader, with the icon of the way in. */
    kind: (s: Scan) => (s.origin === 'upload' ? 'Fichiers' : 'Mails'),
    /** What the last collection brought, under the button. */
    latest: (s: Scan) => {
      if (s.imported > 0) return plural(s.imported, 'ticket importé', 'tickets importés')
      if (s.reread > 0) return plural(s.reread, 'ticket relu', 'tickets relus')
      return s.status === 'failed' ? 'La dernière collecte a échoué.' : 'Aucun nouveau ticket'
    },
    /** What follows the result in the history. */
    outcome: (s: Scan) => {
      if (s.status === 'running') return ''
      const parts = []
      const upload = s.origin === 'upload'
      if (s.imported > 0) parts.push(upload ? plural(s.imported, 'achat chargé', 'achats chargés') : plural(s.imported, 'ticket importé', 'tickets importés'))
      else if (s.status !== 'failed') parts.push(upload ? 'aucun nouvel achat' : 'aucun nouveau ticket')
      if (s.reread > 0) parts.push(plural(s.reread, 'relu', 'relus'))
      if (s.unreadable > 0) parts.push(plural(s.unreadable, 'illisible', 'illisibles'))
      if (s.stillInvalid > 0) parts.push(`${s.stillInvalid} à revoir`)
      const names = s.shops.map((shop) => t.receipts.shop(shop))
      return parts.map((p) => `, ${p}`).join('') + (names.length > 0 ? ` (${names.join(', ')})` : '')
    },
    steps: {
      open: 'Ouvrir la boîte mail',
      search: 'Chercher les tickets',
      read: 'Lire les tickets',
      save: 'Enregistrer les achats',
      settle: 'Mettre la liste à jour',
    },
    state: { waiting: 'En attente', running: 'En cours', done: 'Terminée', failed: 'Échec', skipped: 'Non exécutée' },
    /** The counts of a step, or the reason of its failure as received. */
    detail: (name: ScanStep['name'], s: Scan) => {
      const state = s.steps.find((step) => step.name === name)?.state
      if (state === 'failed') return s.error
      const again = [
        s.reread > 0 && plural(s.reread, 'ticket relu', 'tickets relus'),
        s.stillInvalid > 0 && plural(s.stillInvalid, 'ticket n’a pas pu être relu', 'tickets n’ont pas pu être relus'),
      ].filter(Boolean).map((p) => `, ${p}`).join('')
      const read = `${plural(s.read, 'lu', 'lus')}, ${plural(s.unreadable, 'illisible', 'illisibles')}${again}`
      switch (name) {
        case 'open':
          return ''
        case 'search':
          return state === 'running' ? '' : `${plural(s.found, 'ticket trouvé', 'tickets trouvés')}, ${plural(s.new, 'nouveau', 'nouveaux')}`
        case 'read':
          return state === 'running' ? `${s.read + s.unreadable} sur ${s.new}${again}` : read
        case 'save':
          return `${plural(s.imported, 'importé', 'importés')}, ${plural(s.known, 'déjà connu', 'déjà connus')}`
        case 'settle':
          return state === 'running' ? '' : plural(s.removed, 'produit retiré', 'produits retirés')
      }
    },
  },
  uploads: {
    title: 'Déposer des fichiers',
    text: 'L’application reconnaît le format, puis vous vérifiez avant de charger.',
    drop: 'Déposez vos fichiers ici',
    pick: 'Choisir des fichiers',
    formats: 'PDF reconnus : facture Le Fourgon, tickets Super U et Carrefour.',
    tooMany: (max: number) => `${max} fichiers au maximum. Recommencez avec moins de fichiers.`,
    ways: { shop_mail: 'Mail automatique', forwarded: 'Mail transféré', upload: 'Fichier déposé' } satisfies Record<Exclude<Channel, ''>, string>,
    steps: { 1: 'Analyse', 2: 'Validation' },
    ready: (n: number, all: number) => (n === 0 ? 'Aucun fichier prêt' : `${plural(n, 'fichier prêt', 'fichiers prêts')} sur ${all}`),
    analysed: 'Analyse terminée. Rien n’a encore été chargé.',
    size: (bytes: number) => (bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} Ko` : `${fileSize.format(bytes / 1024 / 1024)} Mo`),
    states: { ready: 'Prêt', loaded: 'Chargé', known: 'Déjà chargé', refused: 'À écarter', unknown: 'Format inconnu' },
    /** An invoice is known by its number; a receipt, by its date. */
    summary: (r: Receipt) => `${r.retailer === 'fourgon' ? `N° ${invoiceNumber(r.number)}, ` : ''}${parisLongDay.format(new Date(r.purchasedAt))}, ${plural(r.lineCount, 'ligne', 'lignes')}, ${money(r.totalCents)}`,
    identity: (r: Receipt) => `N° ${invoiceNumber(r.number)}, ${r.retailer === 'fourgon' ? 'émise le ' : ''}${parisLongDay.format(new Date(r.purchasedAt))}`,
    check: (n: number) => (n < 2 ? 'Vérifier ce fichier' : `Vérifier les ${n} fichiers`),
    add: 'Ajouter des fichiers',
    cancel: 'Annuler',
    validate: 'Vérifiez avant de charger',
    validateText: 'Décochez ce que vous ne voulez pas. Un achat chargé ne se modifie pas, il s’invalide.',
    tick: (r: Receipt) => `Charger ${t.receipts.shop(r)}, ${parisLongDay.format(new Date(r.purchasedAt))}`,
    lines: (n: number, withVat: boolean) => `${plural(n, 'ligne', 'lignes')}${withVat ? ', prix TTC' : ''}`,
    withVat: 'La facture affiche des prix hors taxes. L’application compte ce que vous avez payé, TVA comprise.',
    sums: 'Les lignes font bien le total',
    sumsWithVat: 'Les lignes et la TVA font bien le total',
    neverLoaded: 'Jamais chargé',
    replaces: 'Remplace le ticket que vous avez invalidé',
    newLabels: (n: number) => (n === 0 ? 'Aucun libellé à ranger' : `${plural(n, 'libellé', 'libellés')} à ranger après le chargement`),
    load: (n: number) => (n === 0 ? 'Aucun achat coché' : n === 1 ? 'Charger cet achat' : `Charger ces ${n} achats`),
    loading: 'Chargement en cours',
    backToAnalysis: 'Revenir à l’analyse',
    busy: 'Une collecte est en cours : rien n’a été chargé. Réessayez dans un instant.',
    done: (n: number) => (n === 0 ? 'Aucun achat chargé' : plural(n, 'achat chargé', 'achats chargés')),
    /** Newest first. */
    doneText: (loaded: Receipt[]) => {
      const total = money(loaded.reduce((sum, r) => sum + r.totalCents, 0))
      const [first, last] = [loaded.at(-1), loaded[0]].map((r) => (r ? parisLongDay.format(new Date(r.purchasedAt)) : ''))
      return first === last ? `${total} d’achats, le ${first}.` : `${total} d’achats, du ${first} au ${last}.`
    },
    toSort: (n: number) => (n === 1 ? '1 libellé est à ranger. Avant cela, il ne compte dans aucun rythme.' : `${n} libellés sont à ranger. Avant cela, ils ne comptent dans aucun rythme.`),
    sort: (n: number) => `Ranger ${plural(n, 'libellé', 'libellés')}`,
    again: 'Charger d’autres fichiers',
  },
  reset: {
    title: 'Repartir de zéro',
    text: 'Efface tout votre rangement, pour ranger à nouveau chaque libellé. Vos tickets restent.',
    start: 'Réinitialiser',
    question: 'Tout effacer ?',
    what: (families: number, products: number, aisles: number) =>
      `Aujourd’hui : ${plural(families, 'famille', 'familles')}, ${plural(products, 'produit', 'produits')} et ${plural(aisles, 'rayon', 'rayons')}.`,
    lost: [
      'Tous les libellés reviennent à ranger, même ceux que vous aviez ignorés.',
      'Les produits et les familles sont supprimés, avec leurs réglages et ce que vous avez dit du stock.',
      'Les rayons du plan sont supprimés.',
      'La liste de courses est vidée.',
    ],
    kept: 'Vos tickets et vos mails ne changent pas. Cette action ne peut pas être annulée.',
    confirm: 'Tout effacer',
    cancel: 'Annuler',
    done: 'Tout est effacé. Vos libellés attendent dans Ranger.',
    sort: 'Ouvrir Ranger',
  },
  receipts: {
    link: 'Tous les tickets',
    linkText: 'Chercher un achat, contrôler et faire relire chaque ticket',
    title: (n: number, cents: number) => `${plural(n, 'ticket', 'tickets')}, ${money(cents)}`,
    since: (iso: string) => `Depuis le ${parisLongDay.format(new Date(iso))}.`,
    setAside: (n: number) => (n > 0 ? `${plural(n, 'ticket invalidé n’est pas compté', 'tickets invalidés ne sont pas comptés')}.` : ''),
    rail: 'Les tickets par date, du plus ancien au plus récent',
    month: (iso: string) => parisMonth.format(new Date(iso)),
    key: 'Enseignes et provenances',
    way: (channel: Channel) => (channel ? t.uploads.ways[channel] : t.receipts.channels['']),
    strip: (r: Receipt) =>
      `${t.receipts.shop(r)}, ${t.receipts.way(r.channel)}, ${parisLongDay.format(new Date(r.purchasedAt))}, ${money(r.totalCents)}, ${plural(r.lineCount, 'ligne', 'lignes')}${r.invalidated ? ', invalidé' : ''}`,
    search: 'Chercher un achat',
    searchHint: 'papier toilette, beurre…',
    found: (n: number, cents: number, jars: number) =>
      `${plural(n, 'achat', 'achats')}, ${money(cents)}${jars > 0 ? `, dans ${plural(jars, 'bocal', 'bocaux')}` : ''}`,
    foundNothing: (words: string) => `Aucun achat pour « ${words} ».`,
    places: { unsorted: 'À ranger', ignored: 'Ignorés' },
    foundIn: (n: number, cents: number) => `${plural(n, 'achat', 'achats')}, ${money(cents)}`,
    sortLabel: 'Ranger ce libellé',
    highlight: 'Repérer un rayon',
    noDepartment: 'Aucun',
    spent: (name: string, cents: number) => `${department(name)} : ${money(cents)} en tout`,
    all: 'Du plus récent au plus ancien',
    lines: (n: number) => plural(n, 'ligne', 'lignes'),
    invalidated: 'invalidé',
    empty: 'Aucun ticket pour l’instant',
    emptyText: 'Les tickets apparaîtront ici après la première collecte, ou le premier fichier déposé.',
    collect: 'Ajouter des achats',
    everyShop: 'Voir toutes les enseignes',
    unreadable: (n: number) => plural(n, 'mail illisible', 'mails illisibles'),
    why: unread,
    showMails: (n: number) => (n < 2 ? 'Voir le mail' : `Voir les ${n} mails`),
    sentOn: (iso: string) => `Envoyé le ${parisLongDay.format(new Date(iso))} à ${parisTime.format(new Date(iso))}`,
    noSubject: 'Mail sans objet connu',
    details: ({ line, sums, counts, verdicts: v }: Details): string[] => [
      ...(line === undefined ? [] : [`Ligne : « ${line} »`]),
      ...(sums ? [`${sums.lines ? 'Somme des lignes' : 'Somme des paiements'} : ${money(sums.read)}, total imprimé : ${money(sums.total)}, écart : ${money(Math.abs(sums.read - sums.total))}`] : []),
      ...(counts ? [`Lu : ${t.receipts.pieces(counts.lines, counts.pieces)}. Imprimé : ${t.receipts.pieces(counts.printedLines, counts.printedPieces)}.`] : []),
      ...(v ? [`Contrôles de Gmail : DMARC ${verdict(v.dmarc)}, signature de l’expéditeur (DKIM) ${verdict(v.dkim)}, SPF ${verdict(v.spf)}`] : []),
    ],
    readOn: (iso: string, version: number) => {
      const at = new Date(iso)
      return `Lu le ${parisLongDay.format(at)} à ${parisTime.format(at)}, lecteur version ${version}`
    },
    files: { pdf: 'PDF', text: 'Texte', mail: 'Mail' } satisfies Record<SourceKind, string>,
    nothingKept: 'Aucun fichier conservé pour ce mail.',
    downloadFailed: 'Le téléchargement a échoué. Réessayez.',
    one: (r: { retailer: Retailer; purchasedAt: string }) => `${r.retailer === 'fourgon' ? 'Facture' : 'Ticket'} du ${parisLongDay.format(new Date(r.purchasedAt))}`,
    /** An invoice of Le Fourgon has a date but no time. */
    at: (r: { retailer: Retailer; purchasedAt: string }) => (r.retailer === 'fourgon' ? parisDay.format(new Date(r.purchasedAt)) : t.scans.date(r.purchasedAt)),
    document: (r: { retailer: Retailer; banner?: Banner }) => `${r.retailer === 'fourgon' ? 'Facture' : 'Ticket'} ${t.receipts.shop(r)}`,
    retailers: { '': 'Enseigne inconnue', u: 'Super U', carrefour: 'Carrefour', fourgon: 'Le Fourgon' } satisfies Record<Retailer, string>,
    banners: { '': '', contact: 'Contact', market: 'Market', express: 'Express' } satisfies Record<Banner, string>,
    /** The retailer, with its banner when there is one. */
    shop: (r: { retailer: Retailer; banner?: Banner }) => [t.receipts.retailers[r.retailer], t.receipts.banners[r.banner ?? '']].filter(Boolean).join(' '),
    channels: { '': 'Provenance inconnue', shop_mail: 'Envoyé par l’enseigne', forwarded: 'Transféré par le foyer', upload: 'Déposé dans l’application' } satisfies Record<Channel, string>,
    store: (r: { retailer: Retailer; banner?: Banner; store: string }) => (r.store ? `${t.receipts.shop(r)}, magasin ${r.store}` : t.receipts.shop(r)),
    source: (from: { retailer: Retailer; banner?: Banner; channel: Channel }) => `${t.receipts.shop(from)}. ${t.receipts.channels[from.channel]}.`,
    quantity: (l: ReceiptLine) =>
      l.weightGrams > 0
        ? `${kilos.format(l.weightGrams / 1000)} kg × ${money(l.unitPriceCents)} le kilo`
        : `${l.quantity} × ${money(l.unitPriceCents)}`,
    total: 'Total',
    pieces: (lines: number, pieces: number) => `${plural(lines, 'ligne', 'lignes')}, ${plural(pieces, 'article', 'articles')}`,
    check: 'Contrôle',
    checkText: 'Le texte extrait du PDF, tel que l’application l’a lu.',
    text: 'Texte extrait du PDF',
    noText: 'Le texte n’a pas été conservé. Il le sera à la prochaine lecture de ce ticket.',
    pdf: 'Télécharger le PDF',
    noPdf: 'Aucun PDF n’a été conservé pour ce ticket.',
    capture: 'Capture',
    number: 'Numéro',
    mails: 'Mails d’origine',
    noMail: 'Aucun mail connu pour ce ticket.',
    invalidate: 'Invalider ce ticket',
    again: 'Demander une nouvelle lecture',
    confirmText: 'Ses achats ne compteront plus jusqu’à la prochaine collecte, qui relira le ticket depuis son PDF.',
    confirm: 'Invalider',
    cancel: 'Annuler',
    waiting: 'Ticket invalidé : il ne compte plus.',
    queued: 'La prochaine collecte relira ce ticket.',
    problem: (reason: string) => `La dernière lecture a échoué : ${reason}`,
    kept: 'Le ticket garde sa lecture précédente et compte toujours.',
    notReread: 'relecture échouée',
    rereadAll: 'Relire tous les tickets',
    rereadAllText: 'Chaque ticket sera relu depuis son PDF, puis les nouveaux mails seront collectés. Un ticket qui ne peut pas être relu reste tel quel. Vos rangements et votre liste ne changent pas.',
    rereadAllConfirm: 'Tout relire',
  },
  plan: {
    title: 'Plan du magasin',
    shop: 'Le magasin',
    reserve: 'La réserve',
    free: 'Place libre',
    count: (families: number) => plural(families, 'famille', 'familles'),
    toPlace: (families: number) => `${families} à placer`,
    seeAll: 'Tout voir',
    addAisle: 'Ajouter un rayon',
    find: 'Chercher sur le plan',
    nothing: 'Rien de sélectionné',
    aisles: 'Rayons',
    crates: 'Réserve',
    families: 'Familles',
    products: 'Produits',
    pick: 'Touchez un produit, une famille ou un rayon pour savoir ce que c’est.',
    start: 'Le magasin est vide : tout attend dans la réserve. Glissez une caisse dans le magasin pour créer un premier rayon.',
    readOnly: 'Pour déplacer les produits, ouvrez ce plan sur un écran plus large.',
    family: 'Famille :',
    aisle: 'Rayon :',
    inReserve: 'aucun, dans la réserve',
    countProducts: (products: number) => plural(products, 'produit', 'produits'),
    open: 'Voir les achats et le prix',
    choose: 'Choisir',
    move: 'Déplacer',
    toFamily: 'Déplacer vers la famille',
    toNewFamily: 'En faire une famille du rayon',
    createFamily: 'Créer la famille',
    toAisle: 'Déplacer vers le rayon',
    toNewAisle: 'Mettre dans un nouveau rayon',
    aisleName: 'Nom du rayon',
    rename: 'Renommer',
    renamed: 'Rayon renommé',
    familyRenamed: 'Famille renommée',
    productRenamed: 'Produit renommé',
    productName: 'Nom du produit',
    productHint: 'La quantité écrite dans le nom (250g, x12) sert à calculer votre stock.',
    productTaken: (name: string, family: string) => `Le produit « ${name} » existe déjà${family ? `, dans la famille « ${family} »` : ''}.`,
    labelsFailed: 'Les libellés n’ont pas pu être chargés.',
    moveAisle: 'Déplacer le rayon',
    left: 'À gauche',
    right: 'À droite',
    up: 'Plus haut',
    down: 'Plus bas',
    deleteAisle: 'Supprimer ce rayon vide',
    nameFamily: 'Nom de la nouvelle famille',
    nameAisle: 'Nom du nouveau rayon',
    create: 'Créer',
    cancel: 'Annuler',
    undo: 'Annuler',
    undone: 'Déplacement annulé',
    moved: (product: string, family: string) => `« ${product} » est dans la famille « ${family} »`,
    placed: (families: string[], aisle: string) => `${families.length === 1 ? `« ${families[0]} » est` : `${families.length} familles sont`} dans le rayon « ${aisle} »`,
    aisleCreated: (name: string) => `Rayon « ${name} » créé`,
    aisleMoved: (name: string) => `Rayon « ${name} » déplacé`,
    aisleDeleted: (name: string) => `Rayon « ${name} » supprimé`,
    familyTaken: (name: string, aisle: string) => `La famille « ${name} » existe déjà, ${aisle ? `dans le rayon « ${aisle} »` : 'dans la réserve'}.`,
    aisleTaken: (name: string) => `Le rayon « ${name} » existe déjà.`,
    failed: 'Rien n’a été déplacé : l’action a échoué. Réessayez.',
    mapFailed: 'Le plan n’a pas pu être chargé. Rechargez la page pour réessayer.',
    /** What letting go here would do. */
    would: (plan: Plan, piece: Piece, target: Target): string => {
      const { bay, lid, block } = find(plan, piece) ?? {}
      const families = familiesOf(plan, piece)
      const what = lid ? `« ${lid.product.name} »` : bay ? `« ${bay.shelf.item.name} »` : plural(families.length, 'famille', 'familles')
      switch (target.kind) {
        case 'family':
          return `Mettre ${what} dans la famille « ${find(plan, { kind: 'family', id: target.itemId })?.bay?.shelf.item.name ?? ''} »`
        case 'newFamily':
        case 'aisle': {
          const to = find(plan, { kind: 'aisle', id: target.aisleId })?.block
          const name = to?.kind === 'aisle' ? to.aisle.name : ''
          return target.kind === 'aisle' ? `Mettre ${what} dans le rayon « ${name} »` : `Faire de ${what} une nouvelle famille du rayon « ${name} »`
        }
        case 'place':
          return piece.kind === 'aisle' && block?.kind === 'aisle' ? `Déplacer le rayon « ${block.aisle.name} » ici` : `Créer un rayon ici avec ${what}`
      }
    },
    wouldNothing: 'Lâcher ici ne change rien',
  },
  stock: {
    open: (n: number) => (n > 0 ? `Mettre en rayon (${n})` : 'Mettre en rayon'),
    /** Why there is nothing to propose. */
    nothing: (unknown: number) =>
      unknown === 0 ? 'Aucune famille n’attend dans la réserve.'
        : unknown === 1 ? 'La famille de la réserve est à placer vous-même.' : `Les ${unknown} familles de la réserve sont à placer vous-même.`,
    failed: 'La proposition de mise en rayon n’a pas pu être chargée.',
    preview: 'Proposition, rien n’est enregistré',
    quit: 'Quitter',
    title: (families: number, aisles: number) => `${plural(families, 'famille', 'familles')} dans ${plural(aisles, 'rayon', 'rayons')}`,
    text: 'Décochez ou corrigez ce qui ne va pas. Ce qui est déjà en rayon ne bouge pas.',
    toCheck: 'À vérifier',
    otherAisle: (aisle: string) => `Le ticket dit : ${department(aisle)}`,
    aisleOf: (family: string) => `Rayon de « ${family} »`,
    wholeAisle: (aisle: string) => `Tout le rayon ${aisle}`,
    fresh: 'nouveau',
    unknown: 'À placer vous-même',
    accept: (n: number) => `Mettre ${plural(n, 'famille', 'familles')} en rayon`,
    done: (n: number) => plural(n, 'famille mise en rayon', 'familles mises en rayon'),
    moved: (family: string) => `« ${family} » a déjà été placée ailleurs. Rien n’a été enregistré.`,
    taken: (aisle: string) => `Le rayon « ${aisle} » existe déjà. Rien n’a été enregistré.`,
  },
  review: {
    title: 'Avant de commander',
    progress: (n: number, total: number) => `${n} sur ${total}`,
    rhythm: (days: number) => `Il en faut ${every(days)} environ.`,
    last: (iso: string) => `Dernier achat le ${day(iso)}.`,
    always: 'Vous en prenez à chaque fois.',
    ranOut: 'Vous avez signalé qu’il n’y en a plus.',
    take: 'J’en prends',
    keep: 'J’en ai encore',
    done: 'C’est vérifié',
    added: (n: number) => (n === 0 ? 'Aucune famille ajoutée à la liste.' : `${plural(n, 'famille ajoutée', 'familles ajoutées')} à la liste.`),
    seeList: 'Voir la liste',
    nothing: 'Rien à vérifier aujourd’hui.',
  },
  list: {
    title: (n: number) => (n === 0 ? 'La liste est vide' : `${plural(n, 'produit', 'produits')} à commander`),
    empty: 'Ajoutez ce qui manque, ou vérifiez le placard avant de commander.',
    placeholder: 'Il n’y a plus de…',
    add: 'Ajouter',
    remove: (name: string) => `Retirer ${name}`,
    copy: 'Copier la liste',
    copied: 'Liste copiée',
    line: (name: string, product: string) => (product && product !== name ? `${name} (${product})` : name),
    hint: 'Cochez au fur et à mesure de la commande. Le ticket videra la liste.',
  },
  habits: {
    title: 'Vos habitudes',
    summary: (trips: number, cents: number) => `Vous faites les courses ${decimal.format(trips)} fois par mois, pour ${about(cents)} en moyenne.`,
    since: (iso: string, n: number) => `D’après ${plural(n, 'ticket', 'tickets')} depuis le ${dayWithYear(iso)}.`,
    months: 'Dépenses par mois',
    spending: 'Où part l’argent, sur 90 jours',
    total: (cents: number) => `${about(cents)} au total, par rayon puis par famille`,
    otherPlaces: (n: number) => (n < 2 ? 'Autre rayon' : `Autres rayons (${n})`),
    unsorted: 'Libellés à ranger',
    ignored: 'Libellés ignorés',
    families: 'Vos familles de produits',
    empty: 'Les habitudes apparaîtront avec les premiers tickets.',
  },
  item: {
    /** Above the name of the family. The place is not known at first. */
    level: (place: string | undefined) => place === undefined ? 'Famille' : place === '' ? 'Famille sans rayon' : `Famille du rayon ${department(place)}`,
    rhythm: (days: number) => `Il en faut ${every(days)} environ`,
    unknown: 'Pas encore assez d’achats pour connaître le rythme',
    faster: 'Le rythme s’accélère depuis quelques achats.',
    slower: 'Le rythme ralentit depuis quelques achats.',
    purchases: 'Achats des douze derniers mois',
    /** Counted in packs of a product when its name is given. */
    quantity: (n: number, product: string) => product ? `${decimal.format(n)} × ${product}` : `${decimal.format(n)} ${n < 2 ? 'acheté' : 'achetés'}`,
    sincePrevious: (days: number) => `${plural(days, 'jour', 'jours')} après le précédent`,
    purchasesTotal: (days: number, quantity: number, product: string) => `${plural(days, 'jour d’achat', 'jours d’achat')}, ${product ? 'soit ' : ''}${t.item.quantity(quantity, product)}`,
    noPurchase: (last: string) => `Aucun achat depuis un an. Le dernier date du ${dayWithYear(last)}.`,
    detail: 'Voir le détail',
    chartFailed: 'Le graphique n’a pas pu être chargé. Rechargez la page pour réessayer.',
    price: 'Prix',
    priceOf: (cents: number, perKilo: boolean) => `${money(cents)}${perKilo ? ' au kilo' : ''}`,
    sinceLastPrice: (from: number, to: number) => {
      if (from === to) return 'même prix que le précédent'
      return `${signedMoney.format((to - from) / 100)}${from > 0 ? ` (${signedPercent.format((to - from) / from)})` : ''} depuis le précédent`
    },
    perKilo: 'au kilo',
    priceChange: (from: number, to: number, since: string) => {
      if (from === to) return `${money(to)}, stable depuis le ${dayWithYear(since)}`
      const change = Math.round(((to - from) / from) * 100)
      return `${money(to)}, soit ${change > 0 ? '+' : ''}${change} % depuis le ${dayWithYear(since)}`
    },
    boughtOnce: (cents: number, on: string) => `${money(cents)}, acheté une seule fois, le ${dayWithYear(on)}`,
    toOrder: 'Produit à recommander',
    ranOut: 'Il n’y en a plus',
    elsewhere: 'Acheté ailleurs',
    kind: 'Quand proposer cette famille',
    kinds: { cyclic: 'Quand il en manque', always: 'À chaque fois', occasional: 'Jamais' },
    name: 'Nom de la famille',
    manualDays: 'Durée du produit habituel, en jours',
    save: 'Enregistrer',
    saved: 'Enregistré',
    products: 'Produits de cette famille',
    labels: 'Libellés sur vos tickets :',
    productShown: 'Achats et prix du produit',
    source: (s: LabelSource) => `${t.receipts.retailers[s.retailer]}, ${plural(s.count, 'achat', 'achats')}, dernier ticket le ${dayWithYear(s.at)}`,
    redoText: '« Refaire » renvoie les libellés au rangement. Vos tickets ne changent pas.',
  },
  guide: {
    title: 'Comment ça marche',
    intro: 'Vos tickets et vos factures disent ce que vous achetez. L’application en déduit ce qu’il reste chez vous et ce qu’il faut racheter.',
    levels: { aisle: 'Rayon', family: 'Famille', product: 'Produit', label: 'Libellé', receipt: 'Ticket' },
    example: {
      aisle: 'Crémerie',
      family: 'beurre',
      products: [{ name: 'beurre doux 250g', label: 'BEURRE DX PLAQ.250G' }, { name: 'beurre doux 500g', label: 'BEURRE DX PLAQ.500G' }],
      shop: 'Votre magasin',
      lines: [
        { label: 'BEURRE DX PLAQ.250G', price: '2,80' },
        { label: 'CAFE MOULU ARABICA', price: '3,95' },
        { label: 'BEURRE DX PLAQ.500G', price: '5,20' },
      ],
    },
    caption: 'Le libellé fait le lien : c’est le texte imprimé sur le ticket.',
    data: {
      id: 'donnees', short: 'Les données', title: 'Du rayon au ticket',
      text: 'Tout est rangé en quatre niveaux, du plus large au plus précis. Le dernier vient de vos tickets.',
      terms: [
        { name: 'Rayon', text: 'Une partie du magasin, comme vous la dessinez sur le plan. Il range les familles.' },
        { name: 'Famille', text: 'Ce qui s’épuise, quelle que soit la marque. C’est un bocal du placard : il a un niveau et un rythme.' },
        { name: 'Produit', text: 'Ce que vous achetez, avec sa taille et souvent sa marque. Il a un prix, que l’on suit dans le temps.' },
        { name: 'Libellé', text: 'Le nom imprimé sur le ticket. Un produit peut en avoir plusieurs, par exemple un par enseigne.' },
      ],
    },
    sort: {
      id: 'ranger', short: 'Ranger', title: 'Ranger les libellés', open: 'Ouvrir Ranger',
      text: 'Un ticket abrège les noms. Ranger, c’est dire une fois à quel produit et à quelle famille correspond un libellé.',
      steps: [
        'Vos achats arrivent par mail, ou dans les fichiers que vous déposez.',
        'Chaque nouveau libellé attend dans Ranger, avec un produit et une famille proposés.',
        'Vous validez ou corrigez. Un sac de caisse, par exemple, peut être ignoré.',
      ],
      after: 'Ensuite, ce libellé est reconnu sur tous les tickets, anciens et nouveaux. En cas d’erreur, « Refaire », sur la page de la famille, le renvoie dans Ranger.',
    },
    need: {
      id: 'racheter', short: 'Racheter', title: 'Savoir quand racheter', open: 'Vérifier avant de commander',
      text: 'L’application compare la date de vos achats à votre rythme habituel, et en déduit ce qu’il reste dans chaque bocal.',
      jars: { ok: 'Il en reste pour 7 jours ou plus', low: 'Moins de 7 jours : à racheter', unknown: 'Rythme encore inconnu' },
      rhythm: 'Le rythme est connu après trois jours d’achat différents. Avant cela, vous pouvez donner vous-même une durée, sur la page de la famille.',
      correct: 'C’est une estimation, vous pouvez la corriger',
      answers: [
        { name: 'J’en ai encore', text: 'La famille n’est plus proposée pendant quelque temps.' },
        { name: 'Il n’y en a plus', text: 'Le bocal est vide tout de suite, et la famille va sur la liste.' },
        { name: 'Acheté ailleurs', text: 'Compte comme un achat, même sans ticket.' },
      ],
    },
    list: {
      id: 'liste', short: 'La liste', title: 'La liste de courses', open: 'Ouvrir la liste',
      text: 'La liste contient ce que vous avez décidé d’acheter. L’application propose, elle n’ajoute rien toute seule.',
      steps: [
        'Ajoutez avec « J’en prends » dans Avant de commander, avec « Il n’y en a plus », ou en tapant un nom.',
        'Chaque ligne montre le produit à prendre : celui que vous avez choisi, sinon l’habituel.',
        'Cochez pendant la commande, ou copiez la liste.',
      ],
      after: 'Quand le ticket arrive, ce qui a été acheté quitte la liste. N’importe quel produit de la famille convient.',
    },
    habits: {
      id: 'habitudes', short: 'Les habitudes', title: 'Comprendre vos habitudes', open: 'Ouvrir Habitudes',
      text: 'Habitudes raconte vos courses passées : ce que vous dépensez, où, et à quel rythme. Tout est calculé à partir de vos tickets.',
      example: {
        months: [['2026-07', 21000], ['2026-08', 14500], ['2026-09', 24000], ['2026-10', 26500], ['2026-11', 22000], ['2026-12', 17500]].map(([name, cents]) => ({ name: String(name), cents: Number(cents) })),
        places: [
          { name: 'Crémerie', cents: 14200, families: [{ name: 'fromage', cents: 7900 }, { name: 'beurre', cents: 6300 }] },
          { name: 'Épicerie', cents: 9800, families: [] },
          { name: 'Entretien', cents: 5100, families: [] },
        ],
        rhythm: { family: 'beurre', bought: 'acheté', next: 'à racheter', gap: '3 semaines' },
        family: { aisle: 'Crémerie', name: 'beurre', product: 'beurre doux 250g', label: 'BEURRE DX PLAQ.250G', price: '2,80 €' },
      },
      tripsTitle: 'Vos courses',
      tripsText: 'En haut, le nombre de courses par mois et le panier moyen, sur 90 jours. Dessous, une barre par mois donne les dépenses des six derniers mois.',
      spendingTitle: 'Où part l’argent',
      spendingText: 'Les dépenses de 90 jours, une barre par rayon, le plus cher d’abord. Touchez un rayon pour voir ses familles, puis une famille pour ouvrir sa page.',
      rhythmTitle: 'Le rythme d’une famille',
      rhythmText: 'L’application mesure le temps entre vos achats, en tenant compte des quantités. Elle en déduit la date du prochain.',
      pageTitle: 'La page d’une famille',
      pageText: 'Elle s’ouvre depuis « Vos familles de produits », ou en touchant un bocal dans Placard.',
      parts: [
        { name: 'La famille', text: 'avec son rayon et son rythme.' },
        { name: 'Vos réponses', text: 'quand l’estimation se trompe.' },
        { name: 'Ses réglages', text: ': quand la proposer, son nom, sa durée.' },
        { name: 'Ses produits', text: 'et leurs libellés. « Refaire » les renvoie dans Ranger.' },
        { name: 'Les achats et le prix', text: 'd’un produit à la fois. Touchez un graphique pour lire un jour précis.' },
      ],
    },
    plan: {
      id: 'plan', short: 'Le plan', title: 'Le plan du magasin', open: 'Ouvrir le plan',
      text: 'Le plan sert à ranger vos familles comme dans votre magasin. Placard et les dépenses d’Habitudes suivent aussitôt vos rayons.',
      example: { crate: 'Surgelés', waiting: 'frites', aisle: 'Crémerie', family: 'beurre', product: 'beurre doux 250g', other: 'lait' },
      parts: [
        { name: 'La réserve', text: 'garde les familles que personne n’a placées, dans une caisse par rayon du ticket.' },
        { name: 'Un rayon', text: 'est à vous : vous choisissez son nom et sa place.' },
        { name: 'Une famille', text: 'est entourée de pointillés. Chaque boîte est un de ses produits.' },
        { name: 'Une place libre', text: 'attend un nouveau rayon.' },
      ],
      zoomTitle: 'Se rapprocher',
      zoomText: 'La molette ou deux doigts changent la distance. Glissez le fond pour vous déplacer, et « Tout voir » pour revenir à l’ensemble.',
      zoom: ['De loin : les rayons', 'Plus près : les familles', 'De près : les produits'],
      movesTitle: 'Déplacer',
      movesText: 'Glissez, puis lâchez. Ce qui va recevoir s’éclaire, et une phrase dit ce qui va se passer.',
      moves: {
        family: { name: 'Une famille vers un rayon', text: 'Elle s’y range, avec tous ses produits. Prenez-la par son nom, sous les boîtes.' },
        product: { name: 'Un produit vers une famille', text: 'Il change de famille, avec ses achats et ses prix. Prenez-le par sa boîte.' },
        crate: { name: 'Une famille vers une place libre', text: 'Un nouveau rayon est créé, et vous choisissez son nom. Une caisse entière de la réserve se glisse de la même façon.' },
        aisle: { name: 'Un rayon vers une autre place', text: 'Il se déplace avec ses familles. Prenez-le par son nom.' },
      },
      moreTitle: 'Bon à savoir',
      more: [
        { name: 'Annuler', text: 'Revient sur le dernier déplacement.' },
        { name: 'Sans glisser', text: 'Touchez un élément : le panneau propose les mêmes déplacements. Il permet aussi de renommer un produit, une famille ou un rayon, et de supprimer un rayon vide.' },
        { name: 'Les libellés d’un produit', text: 'Touchez un produit : le panneau montre les noms que vos tickets lui donnent.' },
        { name: 'Chercher sur le plan', text: 'Choisissez un rayon, une famille ou un produit dans la liste, et le plan s’en approche.' },
        { name: 'Mettre en rayon', text: 'Le bouton propose un rayon pour chaque famille de la réserve, comme dans un supermarché. Vous corrigez, puis vous validez tout d’un coup. Vos rayons ne bougent pas, et vous pouvez recommencer après de nouveaux achats.' },
        { name: 'Rangement automatique', text: 'Une famille que vous n’avez pas placée va d’elle-même dans le rayon qui porte le nom imprimé sur vos tickets, s’il existe.' },
        { name: 'Sur un téléphone', text: 'Le plan se consulte seulement. Pour déplacer, il faut un écran plus large.' },
      ],
    },
    admin: {
      id: 'administration', short: 'Administration', title: 'D’où viennent vos achats', open: 'Ouvrir Administration',
      text: 'Vos achats arrivent de deux façons : par mail, ou dans des fichiers que vous déposez. Administration montre les deux, enseigne par enseigne.',
      ways: {
        shop_mail: 'Super U envoie ses tickets dans votre boîte. Rien à faire.',
        forwarded: 'Carrefour n’envoie rien : transférez-vous le PDF du ticket, ou déposez-le.',
        upload: 'Factures Le Fourgon, tickets Super U et Carrefour, en PDF.',
      },
      uploadTitle: 'Déposer des fichiers',
      uploadTexts: [
        'L’analyse reconnaît le format de chaque fichier d’après son contenu. Vous vérifiez ensuite les lignes et le total, et vous décochez ce que vous ne voulez pas.',
        'Rien n’est chargé avant « Charger ». Si vous partez avant, il n’en reste aucune trace.',
        'On ne corrige rien à cette étape : un fichier mal lu ne se charge pas. Une facture imprimée hors taxes est comptée TTC, comme vous l’avez payée.',
      ],
      upload: {
        files: [{ name: 'facture.pdf', state: 'ready' }, { name: 'facture-octobre.pdf', state: 'known' }, { name: 'notice.pdf', state: 'unknown' }] as const,
        load: 'Charger',
        lines: 4,
        cents: 3937,
      },
      collectTitle: 'Chercher les tickets',
      collectText: 'Ce bouton lance une collecte, qui peut aussi démarrer toute seule à heures régulières. Vous la suivez étape par étape :',
      steps: {
        open: 'Vos mails ne sont jamais modifiés.',
        search: 'Seuls les mails de vos enseignes comptent.',
        read: 'Chaque ligne du PDF est relevée et le total vérifié.',
        save: 'Un ticket déjà connu n’est pas compté deux fois.',
        settle: 'Ce que vous venez d’acheter quitte la liste.',
      },
      railTitle: 'Tous les tickets',
      railText: 'Chaque bande est un ticket, du plus ancien au plus récent. Elle pend à une pince qui porte les lettres de son enseigne, et en prend la couleur. Sa longueur est son total, ses tranches sont les rayons de votre plan où se rangent ses achats, quelle que soit l’enseigne. « Repérer un rayon » met les siennes en jaune et le reste en gris. Touchez une bande pour ouvrir le ticket.',
      resetText: '« Réinitialiser » efface tout votre rangement (libellés, produits, familles, rayons et liste) pour repartir de zéro. Vos tickets restent.',
      searchText: '« Chercher un achat » retrouve tous vos achats d’un mot, par exemple « beurre », avec leur nombre et leur total.',
      invalidateTitle: 'Un ticket mal lu',
      invalidateText: 'Ouvrez-le et comparez-le à son PDF. S’il y a une erreur, invalidez-le : il ne compte plus nulle part, et la prochaine collecte le relit.',
      invalidate: { wrong: 'Une erreur', aside: 'Invalidé, mis de côté', again: 'Relu, il compte' },
      after: 'Un ticket illisible n’est jamais deviné ni ignoré en silence : il est signalé ici et dans Placard.',
    },
  },
  sort: {
    title: 'Ranger les libellés',
    text: 'Le produit garde sa marque et sa quantité, pour suivre son prix. La famille dit ce qui manque au placard.',
    seen: (n: number, dept: string) => `Acheté ${n} fois, ${dept ? `rayon ${department(dept)}` : 'sans rayon'}`,
    seenAt: (retailers: Retailer[]) => enumerate(retailers.map((r) => t.receipts.retailers[r])),
    product: 'Produit',
    productPlaceholder: 'beurre doux 250g',
    family: 'Famille',
    familyPlaceholder: 'beurre',
    toCheck: (words: string[]) => `À vérifier, peut-être abrégé : ${enumerate(words)}`,
    familyToCheck: 'Famille à vérifier : ce produit n’est pas reconnu.',
    joins: 'Ce libellé rejoindra un produit déjà suivi, dans sa famille.',
    creates: 'Un nouveau produit sera créé.',
    similar: 'Déjà suivis',
    more: (n: number) => `et ${plural(n, 'autre', 'autres')}`,
    assign: 'Ranger',
    ignore: 'Ignorer',
    done: 'Tous les libellés sont rangés',
    batchText: 'Décochez ce qui ne va pas, ou touchez un nom pour le corriger.',
    batch: (n: number) => (n === 0 ? 'Aucun produit coché' : `Ranger ${n < 2 ? 'ce produit' : `ces ${n} produits`}`),
    tick: (product: string) => `Ranger ${product}`,
    edit: (label: string) => `Corriger les noms de ${label}`,
    newProduct: 'nouveau',
    newFamily: 'nouvelle',
    oneByOne: 'Ranger un par un',
    byBatch: 'Ranger par lot',
    sorted: (n: number) => plural(n, 'libellé rangé', 'libellés rangés'),
    setAside: 'Libellé ignoré',
    undo: 'Annuler',
    refused: (label: string, why: Refusal) => `Rien n’a été rangé. ${label}\u00a0: ${refusals[why]}`,
    left: (n: number) => plural(n, 'libellé restant', 'libellés restants'),
    ignored: 'Libellés ignorés',
    redo: 'Refaire',
    redoLabel: (label: string) => `Refaire le nom de ${label}`,
  },
}
