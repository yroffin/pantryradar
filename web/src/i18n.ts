// Every text on screen lives here, in French. Code stays in English (ADR 0006).

const euros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR' })
const roundEuros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR', maximumFractionDigits: 0 })
const decimal = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
const shortDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', timeZone: 'UTC' })
const longDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })
const month = new Intl.DateTimeFormat('fr-FR', { month: 'short', timeZone: 'UTC' })

/** French plural: 0 and 1 are singular. */
export const plural = (n: number, one: string, many: string) => `${n} ${Math.abs(n) < 2 ? one : many}`

export const money = (cents: number) => euros.format(cents / 100)
export const about = (cents: number) => roundEuros.format(cents / 100)
export const day = (iso: string) => shortDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
export const dayWithYear = (iso: string) => longDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
export const monthName = (yearMonth: string) => month.format(new Date(`${yearMonth}-01T00:00:00Z`))

/** Shops print departments in capitals. */
export const department = (name: string) => name.charAt(0) + name.slice(1).toLocaleLowerCase('fr')

/** A duration in the unit people would use. */
export function duration(days: number): string {
  const n = Math.max(1, Math.round(days))
  if (n < 14) return plural(n, 'jour', 'jours')
  if (n < 60) return `${Math.round(n / 7)} semaines`
  return `${Math.round(n / 30)} mois`
}

/** Names listed as in speech: a, b et c. */
export const enumerate = (names: string[]) => new Intl.ListFormat('fr', { type: 'conjunction' }).format(names)

export const t = {
  appName: 'Placard',
  tabs: { pantry: 'Placard', list: 'Liste', habits: 'Habitudes' },
  loading: 'Chargement',
  retry: 'Réessayer',
  offline: 'Impossible de joindre le serveur. Vérifiez la connexion, puis réessayez.',
  actionFailed: 'L’action n’a pas été enregistrée. Réessayez.',
  back: 'Retour',
  login: {
    title: 'Ce qu’il reste dans le placard',
    text: 'Vos tickets de caisse disent ce que vous achetez, et quand il faudra en racheter.',
    google: 'Se connecter avec Google',
    demoPassword: 'Mot de passe de démonstration',
    demo: 'Ouvrir la démonstration',
    failed: 'La connexion a échoué. Recommencez.',
    refused: 'Ce compte n’est pas autorisé. Ajoutez son adresse à ALLOWED_EMAILS, puis redémarrez le serveur.',
    pending: 'Connexion en cours',
  },
  pantry: {
    allGood: 'Rien ne manque pour l’instant',
    missing: (names: string[], more: number) =>
      more > 0
        ? `Bientôt fini : ${names.join(', ')} et ${plural(more, 'autre', 'autres')}`
        : `Bientôt fini : ${enumerate(names)}`,
    review: (n: number) => `Vérifier ${plural(n, 'produit', 'produits')}`,
    sort: (n: number) => `Ranger ${plural(n, 'libellé', 'libellés')} de ticket`,
    other: 'Pas encore assez d’achats',
    otherText: 'Il faut trois achats pour connaître le rythme d’un produit.',
    forgotten: 'Plus dans vos habitudes',
    empty: 'Le placard est vide',
    emptyText: 'Importez vos tickets de caisse, puis rangez leurs libellés : le placard se remplit tout seul.',
    scan: 'Chercher les tickets',
    scanning: 'Recherche en cours',
    scanned: (n: number) => (n === 0 ? 'Aucun nouveau ticket' : plural(n, 'ticket importé', 'tickets importés')),
    failedMails: (n: number) => `${plural(n, 'ticket n’a pas pu être lu', 'tickets n’ont pas pu être lus')}`,
    ranOut: 'fini',
    left: (days: number) => duration(days),
    onList: 'sur la liste',
    toBuy: 'à racheter',
  },
  review: {
    title: 'Avant de commander',
    progress: (n: number, total: number) => `${n} sur ${total}`,
    rhythm: (days: number) => `Il en faut tous les ${duration(days)} environ.`,
    last: (iso: string) => `Dernier achat le ${day(iso)}.`,
    always: 'Vous en prenez à chaque fois.',
    ranOut: 'Vous avez signalé qu’il n’y en a plus.',
    take: 'J’en prends',
    keep: 'J’en ai encore',
    done: 'C’est vérifié',
    added: (n: number) => (n === 0 ? 'Aucun produit ajouté à la liste.' : `${plural(n, 'produit ajouté', 'produits ajoutés')} à la liste.`),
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
    hint: 'Cochez au fur et à mesure de la commande. Le ticket videra la liste.',
  },
  habits: {
    title: 'Vos habitudes',
    summary: (trips: number, cents: number) => `Vous faites les courses ${decimal.format(trips)} fois par mois, pour ${about(cents)} en moyenne.`,
    since: (iso: string, n: number) => `D’après ${plural(n, 'ticket', 'tickets')} depuis le ${dayWithYear(iso)}.`,
    months: 'Dépenses par mois',
    departments: 'Où part l’argent, sur 90 jours',
    products: 'Vos produits',
    empty: 'Les habitudes apparaîtront avec les premiers tickets.',
    logout: 'Se déconnecter',
  },
  item: {
    rhythm: (days: number) => `Il en faut tous les ${duration(days)} environ`,
    unknown: 'Pas encore assez d’achats pour connaître le rythme',
    faster: 'Le rythme s’accélère depuis quelques achats.',
    slower: 'Le rythme ralentit depuis quelques achats.',
    purchases: 'Achats des douze derniers mois',
    price: 'Prix',
    perKilo: 'au kilo',
    priceChange: (from: number, to: number, since: string) => {
      if (from === to) return `${money(to)}, stable depuis le ${dayWithYear(since)}`
      const change = Math.round(((to - from) / from) * 100)
      return `${money(to)}, soit ${change > 0 ? '+' : ''}${change} % depuis le ${dayWithYear(since)}`
    },
    ranOut: 'Il n’y en a plus',
    elsewhere: 'Acheté ailleurs',
    kind: 'Quand le proposer',
    kinds: { cyclic: 'Quand il en manque', always: 'À chaque fois', occasional: 'Jamais' },
    name: 'Nom',
    manualDays: 'Durée d’une unité, en jours',
    save: 'Enregistrer',
    saved: 'Enregistré',
    labels: 'Sur vos tickets',
  },
  sort: {
    title: 'Ranger les libellés',
    text: 'Donnez à chaque libellé le nom que vous utilisez à la maison. Plusieurs marques peuvent partager un nom.',
    seen: (n: number, dept: string) => `Acheté ${n} fois, rayon ${department(dept)}`,
    placeholder: 'Beurre, café…',
    assign: 'Ranger',
    ignore: 'Ignorer',
    done: 'Tous les libellés sont rangés',
    left: (n: number) => plural(n, 'libellé restant', 'libellés restants'),
  },
}
