package domain

// The vocabulary of receipts (ADR 0013). Keys are folded (see Fold), up to three words. The
// value is what they stand for, "" when they say nothing of the product.
var vocabulary = merge(
	// Packaging, sizes in words, technical words and promotions.
	leftOut("plaq", "plaquette", "sach", "sachet", "sachets", "bq", "barq", "barquette", "bk", "brique", "bte",
		"boite", "btl", "blle", "bouteille", "pet", "paq", "paquet", "pqt", "bocal", "bcl", "pot", "caisse",
		"seau", "stx", "uht", "mg", "4/4", "offert", "offerts", "env", "udm", "ls", "pack", "lot",
		"kg"), // sold by weight; after a number, it is a quantity
	map[string]string{
		// Dairy.
		"a": "à", "cr": "crème", "creme": "crème", "cremes": "crèmes", "ent": "entière", "lait ent": "lait entier",
		"epaisse": "épaisse", "legere": "légère", "liq": "liquide",
		"ecr": "écrémé", "1/2 ecr": "demi-écrémé", "1/2 ecreme": "demi-écrémé", "demi ecr": "demi-écrémé",
		"1/2 sel": "demi-sel", "dx": "doux", "dces": "douces", "beur": "beurre", "yrt": "yaourt", "yt": "yaourt",
		"yao": "yaourt", "yaourt": "yaourt", "nat": "nature", "vanil": "vanille",
		"frais": "frais", "frai": "fraîche", "fraiche": "fraîche", "fraich": "fraîche",
		"l cru": "lait cru", "lc": "lait cru", "rape": "râpé", "rapee": "râpée", "rap": "râpé",
		"parmig": "parmigiano", "camemb": "camembert", "emment": "emmental", "comte": "comté", "from": "fromage",

		// Eggs, meat, fish.
		"oeuf": "œuf", "oeufs": "œufs", "pl air": "plein air", "plein air": "plein air", "blc": "blanc",
		"jamb": "jambon", "andouil": "andouille", "sauciss": "saucisse",
		"hach": "haché", "hache": "haché", "stk": "steak", "steack": "steak",
		"roti": "rôti", "rotie": "rôtie", "grign": "grignottes", "saum": "saumon", "crevet": "crevettes",
		"emince": "émincé", "eminces": "émincés", "panes": "panés", "pane": "pané", "fum": "fumé", "fume": "fumé",
		"s os": "sans os", "sup": "supérieur",
		// Fruit, vegetables, groceries.
		"legumes": "légumes", "leg verts": "légumes verts", "harico": "haricots",
		"haric": "haricots", "vrt": "vert", "vrts": "verts", "tfins": "très fins", "t fins": "très fins",
		"ext fins": "extra fins", "ext": "extra", "carot": "carottes", "tom": "tomate", "pdt": "pommes de terre",
		"pom": "pomme", "mache": "mâche", "pous": "pousse", "crout": "croûtons", "croutons": "croûtons",
		"echal": "échalote", "echalote": "échalote",
		"echalotes": "échalotes", "epinards": "épinards", "celeri": "céleri", "puree": "purée",
		"compote": "compote", "ble": "blé", "epeautre": "épeautre", "pates": "pâtes", "cafe": "café",
		"moul": "moulu", "the": "thé", "framb": "framboise", "fraise": "fraise", "choco": "chocolat",
		"choc": "chocolat", "noel": "noël", "crepe": "crêpe", "crepes": "crêpes", "fourr": "fourrées",
		"gateau": "gâteau", "gateaux": "gâteaux", "galet": "galettes", "sce": "sauce", "vge": "vierge",
		"moutarde": "moutarde", "sarrasin": "sarrasin", "noisettes": "noisettes", "biere": "bière",
		"bieres": "bières", "rge": "rouge", "blch": "blanche",
		// Household.
		"lav": "lavages", "eponge": "éponge", "eponges": "éponges", "gratt": "grattantes", "litiere": "litière", "poignee": "poignée",
		"steril": "stérilisé", "reutilisable": "réutilisable",
		// Whole words often printed before a dot: nothing to check there.
		"sauce": "sauce", "tricolor": "tricolore", "vanille": "vanille", "poulet": "poulet", "saumon": "saumon",
		"beurre": "beurre", "lait": "lait", "nature": "nature", "bio": "bio", "aop": "aop", "igp": "igp",
		"bbc": "bbc", "thon": "thon", "ail": "ail", "coppa": "coppa", "chocolat": "chocolat", "fruit": "fruit",
		"part": "part", "curry": "curry", "extra": "extra",
	},
)

type meaning struct{ department, words string }

// byDepartment holds the abbreviations whose meaning depends on the department. Elsewhere,
// they are to check.
var byDepartment = map[string][]meaning{
	"roq":  {{"FROMAGE", "roquefort"}, {"LEGUME", "roquette"}},
	"plt":  {{"CHIEN", "poulet"}, {"CHAT", "poulet"}, {"VOL", "poulet"}, {"TRAITEUR", "poulet"}},
	"sauc": {{"CHARC", "saucisson"}, {"BOUCH", "saucisse"}},
	"rs":   {{"VIN", "rosé"}},
	"b":    {{"BIERE", "bière"}},
	"blle": {{"CHIEN", "boulettes"}},
	"des":  {{"ULTRA FRAIS", "dessert"}, {"LAIT", "dessert"}},
	"bois": {{"LAIT", "boisson"}, {"BOISSON", "boisson"}},
	"ep":   {{"LAIT", "épaisse"}, {"ULTRA FRAIS", "épaisse"}},
	"leg":  {{"LAIT", "légère"}, {"ULTRA FRAIS", "légère"}, {"SURGELE", "légumes"}},
	"past": {{"FRUIT", "pastèque"}, {"CONFISERIE", "pastilles"}},
}

// vague words are not enough to name a family: "sauce poivre", not "sauce".
var vague = set("sauce", "pain", "mini", "maxi", "petit", "petits", "petite", "petites", "jeune", "jeunes", "boisson",
	"filet", "filets", "kit", "dessert", "duo", "plat", "jus", "huile", "fromage", "haricot", "haricots", "chou",
	"mc", "produit", "assortiment", "steak", "sac", "sacs")

// linking words do not count as the second word of a family.
var linking = set("de", "du", "des", "au", "aux", "a", "à", "en", "et", "la", "le", "les", "sans", "avec")

func leftOut(words ...string) map[string]string {
	out := make(map[string]string, len(words))
	for _, w := range words {
		out[w] = ""
	}
	return out
}

func set(words ...string) map[string]bool {
	out := make(map[string]bool, len(words))
	for _, w := range words {
		out[w] = true
	}
	return out
}

func merge(maps ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}
