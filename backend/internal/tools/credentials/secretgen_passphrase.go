package credentials

import (
	"context"
	"math"
	"sort"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// passphraseWords 是可发音口令的单词表。
//
// 全部是**常见、易读、无歧义**的英文单词；不含真实人名、地名或
// 任何与凭据相关的词条。
//
// 词表越大，每个单词携带的熵越多：N 个词给出 log2(N) bit。
var passphraseWords = []string{
	"acorn", "adobe", "agent", "alarm", "album", "alley", "almond", "aloha",
	"amber", "anchor", "angle", "ankle", "apron", "arbor", "arch", "arctic",
	"arena", "armor", "arrow", "aspen", "attic", "autumn", "avenue", "awake",
	"axis", "badge", "bagel", "balcony", "ballad", "bamboo", "banana", "banner",
	"barley", "basil", "basin", "batch", "beach", "beacon", "bean", "beetle",
	"bench", "berry", "bicycle", "bingo", "birch", "biscuit", "bison", "blanket",
	"blaze", "blend", "blossom", "bluff", "bobcat", "bolt", "bonnet", "bounty",
	"boulder", "bouquet", "brace", "braid", "brand", "brass", "breeze", "brick",
	"bridge", "bronze", "brook", "brush", "bubble", "bucket", "buffalo", "bugle",
	"bulb", "bundle", "bunker", "burrow", "bushel", "butter", "cabin", "cactus",
	"camel", "canal", "candle", "cannon", "canyon", "cape", "capital", "cargo",
	"carpet", "carrot", "cartoon", "cascade", "castle", "cedar", "celery", "cellar",
	"cement", "census", "chalk", "chapel", "charm", "chart", "chestnut", "chimney",
	"chip", "chisel", "cider", "cinema", "circle", "circus", "citrus", "civic",
	"clamp", "clay", "cliff", "climate", "clip", "cloak", "clock", "clover",
	"cluster", "coast", "cobalt", "cocoa", "coffee", "collar", "colony", "column",
	"comet", "compass", "concert", "condor", "conduit", "cookie", "copper", "coral",
	"cord", "corn", "cosmos", "cottage", "county", "cousin", "coyote", "cradle",
	"crane", "crater", "crayon", "creek", "crest", "cricket", "crimson", "crisp",
	"critic", "crop", "cross", "crowd", "crown", "cruise", "crumb", "crystal",
	"cuckoo", "cushion", "cycle", "dagger", "dairy", "daisy", "dancer", "dawn",
	"daylight", "decoy", "delta", "denim", "depot", "desert", "design", "diagram",
	"diamond", "diary", "dice", "diesel", "diner", "dinner", "diploma", "disco",
	"dish", "dock", "dolphin", "dome", "donkey", "dough", "dove", "draft",
	"dragon", "drape", "dream", "dress", "drift", "drill", "drum", "duck",
	"dune", "dusk", "dynamo", "eagle", "easel", "echo", "eclipse", "edge",
	"editor", "elbow", "elder", "element", "elite", "ember", "emblem", "emerald",
	"empire", "engine", "entry", "equal", "errand", "essay", "estate", "evening",
	"event", "exact", "exit", "expert", "explorer", "export", "extra", "fabric",
	"factor", "fairway", "falcon", "family", "fantasy", "farm", "fathom", "fauna",
	"feather", "fedora", "fennel", "ferry", "festival", "fiddle", "field", "fife",
	"figure", "filter", "finch", "finger", "finish", "fitness", "flame", "flask",
	"fleet", "flint", "flock", "florist", "flute", "foam", "foil", "folder",
	"folk", "forge", "formal", "formula", "fort", "fossil", "fountain", "fox",
	"frame", "freckle", "fresh", "fridge", "friend", "frost", "fruit", "fuel",
	"funnel", "furnace", "galaxy", "gallery", "gallon", "garage", "garden", "garlic",
	"gate", "gather", "gauge", "gazebo", "gecko", "genius", "genre", "ghost",
	"giant", "ginger", "giraffe", "glacier", "glider", "globe", "gloom", "glove",
	"goat", "goggles", "gondola", "goose", "gown", "grade", "grain", "granite",
	"grape", "grass", "gravel", "green", "grid", "grill", "grove", "guitar",
	"gulf", "gutter", "habitat", "hail", "hall", "hammer", "hamster", "harbor",
	"harvest", "hatch", "hawk", "hazel", "heather", "hedge", "helmet", "heron",
	"hickory", "highway", "hill", "hinge", "hollow", "honey", "horizon", "horn",
	"horse", "hotel", "hour", "house", "hurdle", "husky", "iceberg", "igloo",
	"image", "impact", "import", "inbox", "index", "inlet", "insect", "ivory",
	"jacket", "jaguar", "jelly", "jersey", "jewel", "jockey", "journal", "journey",
	"judge", "juice", "jungle", "junior", "kayak", "kernel", "kettle", "kite",
	"kitten", "knight", "knob", "koala", "label", "ladder", "lagoon", "lake",
	"lamb", "lamp", "lance", "lane", "lantern", "laptop", "laser", "lava",
	"lawn", "layer", "leaf", "lecture", "ledge", "lemon", "lens", "leopard",
	"letter", "level", "lever", "library", "license", "lilac", "lily", "lime",
	"linen", "lion", "liquid", "lizard", "llama", "loaf", "lobby", "lobster",
	"locker", "lodge", "loft", "logo", "lotus", "lounge", "lunar", "lunch",
	"lyric", "machine", "magnet", "magnolia", "mailbox", "mammal", "mango", "manor",
	"mansion", "maple", "marble", "marsh", "mask", "match", "meadow", "medal",
	"melon", "memo", "mentor", "mercury", "mesa", "message", "metal", "meteor",
	"meter", "method", "metric", "midnight", "mile", "milk", "mimic", "mineral",
	"mint", "minute", "mirror", "mission", "mixture", "mobile", "model", "module",
	"moment", "monsoon", "monument", "mood", "moon", "moral", "morning", "mosaic",
	"moss", "motif", "motion", "motor", "mount", "mountain", "mouse", "movie",
	"muffin", "mug", "mule", "mural", "mushroom", "music", "mussel", "napkin",
	"nation", "nature", "naval", "neck", "needle", "neon", "nephew", "nerve",
	"nest", "network", "neutral", "nickel", "niece", "night", "ninja", "noble",
	"noise", "noodle", "noon", "north", "nose", "novel", "nozzle", "nugget",
	"number", "nurse", "oak", "oasis", "oat", "ocean", "octave", "october",
	"office", "olive", "omega", "onion", "opera", "option", "orbit", "orchard",
	"orchid", "organ", "origin", "otter", "outfit", "outlet", "outline", "oven",
	"owl", "oxide", "oyster", "pace", "pack", "paddle", "pail", "paint",
	"palace", "palm", "panda", "panel", "pantry", "paper", "parade", "parcel",
	"parent", "park", "parrot", "parsley", "party", "pasta", "pastry", "patch",
	"path", "patrol", "pattern", "pause", "peace", "peach", "peak", "peanut",
	"pear", "pearl", "pebble", "pedal", "pelican", "pencil", "people", "pepper",
	"petal", "phone", "piano", "picnic", "picture", "piece", "pier", "pigeon",
	"pillar", "pillow", "pilot", "pin", "pine", "pineapple", "pink", "pint",
	"pioneer", "pipe", "pistol", "pitch", "pizza", "place", "plain", "plan",
	"plane", "planet", "plank", "plant", "plaid", "plate", "plot", "plug",
	"plum", "plumber", "pocket", "podium", "poem", "poet", "point", "polar",
	"pole", "policy", "pond", "pony", "pool", "popcorn", "port", "portal",
	"porter", "poster", "pot", "potato", "pottery", "pouch", "poultry", "powder",
	"power", "prairie", "praise", "prance", "present", "pretty", "preview", "priest",
	"prince", "printer", "prism", "prize", "product", "profile", "program", "project",
	"prompt", "proof", "prop", "protect", "proud", "prove", "prune", "public",
	"pudding", "puffin", "pull", "pulp", "pulse", "pumpkin", "punch", "pupil",
	"puppy", "purple", "purse", "puzzle", "pyramid", "quality", "quantum", "quarry",
	"quarter", "queen", "query", "quest", "queue", "quick", "quiet", "quill",
	"quilt", "quota", "quote", "rabbit", "raccoon", "radar", "radio", "radish",
	"raft", "rail", "rain", "rainbow", "raisin", "rally", "ranch", "random",
	"ranger", "rapid", "rascal", "ratio", "rattle", "raven", "reach", "react",
	"realm", "reason", "rebel", "recipe", "record", "reef", "reflect", "refuge",
	"region", "relay", "relief", "remain", "remedy", "remind", "remote", "render",
	"renew", "rental", "repair", "repeat", "report", "reptile", "rescue", "resort",
	"result", "retail", "retain", "retro", "return", "reveal", "review", "reward",
	"rhino", "rhythm", "ribbon", "ridge", "rifle", "right", "ring", "ripple",
	"risk", "ritual", "river", "road", "robin", "robot", "rocket", "rock",
	"rodeo", "role", "roll", "roof", "rookie", "room", "rooster", "root",
	"rope", "rose", "roster", "rotate", "round", "route", "rubber", "ruby",
	"rug", "ruin", "rule", "ruler", "rumor", "runner", "runway", "rural",
	"rush", "rust", "saddle", "safari", "sage", "sail", "sailor", "salad",
	"salmon", "salon", "salt", "sample", "sand", "sandbar", "satellite", "satin",
	"sauce", "sausage", "scale", "scan", "scarf", "scene", "scent", "scheme",
	"scholar", "school", "science", "scooter", "score", "scorpion", "scout", "scrap",
	"screen", "screw", "script", "scroll", "sculpture", "seal", "search", "season",
	"secret", "sector", "secure", "seed", "segment", "senate", "senior", "sensor",
	"sequel", "serial", "series", "serve", "session", "settle", "shadow", "shaft",
	"shallow", "shape", "share", "shark", "sharp", "shed", "sheep", "sheet",
	"shelf", "shell", "shield", "shift", "shimmer", "ship", "shirt", "shock",
	"shoe", "shop", "shore", "short", "shoulder", "shovel", "shower", "shrimp",
	"shrine", "shutter", "sibling", "side", "signal", "silk", "silver", "similar",
	"simple", "single", "sink", "siren", "sister", "site", "skate", "sketch",
	"ski", "skill", "skirt", "sky", "slate", "sled", "sleeve", "slice",
	"slide", "slim", "slip", "slogan", "slope", "slot", "slow", "smart",
	"smile", "smoke", "snail", "snake", "snow", "soap", "soccer", "social",
	"sock", "soda", "sofa", "soil", "solar", "soldier", "solid", "solution",
	"son", "song", "soon", "sort", "soul", "sound", "soup", "source",
	"south", "space", "spark", "spatial", "speaker", "special", "species", "speech",
	"sphere", "spice", "spider", "spike", "spiral", "spirit", "splash", "spoon",
	"sport", "spot", "spray", "spring", "sprinkle", "square", "squid", "stable",
	"stadium", "stage", "stair", "stamp", "stand", "star", "start", "state",
	"station", "statue", "status", "steady", "steam", "steel", "steep", "steer",
	"stem", "step", "stereo", "stick", "still", "sting", "stir", "stitch",
	"stool", "stop", "storage", "store", "storm", "story", "stove", "strand",
	"stream", "street", "stretch", "strike", "string", "strong", "studio", "study",
	"stumble", "style", "subject", "subway", "success", "sugar", "suit", "summer",
	"summit", "sun", "sunflower", "sunset", "super", "supply", "support", "surf",
	"surge", "survey", "sushi", "swamp", "swan", "sweater", "swift", "swim",
	"swing", "switch", "sword", "symbol", "syrup", "system", "table", "tablet",
	"tackle", "tag", "tail", "tailor", "talent", "tank", "tape", "target",
	"task", "tavern", "team", "tempo", "tenant", "tennis", "tent", "term",
	"terminal", "terrain", "textile", "texture", "theater", "theme", "theory", "therapy",
	"thermos", "thick", "thigh", "thimble", "thing", "third", "thorn", "thought",
	"thread", "thrift", "throne", "through", "throw", "thumb", "thunder", "ticket",
	"tide", "tiger", "tile", "timber", "time", "tin", "tiny", "tip",
	"title", "toaster", "today", "toe", "tomato", "tone", "tongue", "tool",
	"tooth", "topaz", "topic", "torch", "tornado", "tortoise", "total", "totem",
	"toucan", "touch", "tour", "towel", "tower", "town", "toy", "track",
	"tractor", "trade", "traffic", "train", "transit", "trap", "travel", "tray",
	"treasure", "treat", "trend", "trial", "triangle", "tribe", "trick", "trigger",
	"trim", "trio", "trip", "trophy", "trout", "truck", "trumpet", "trunk",
	"trust", "truth", "tube", "tulip", "tuna", "tunnel", "turbine", "turkey",
	"turtle", "tutor", "twelve", "twenty", "twin", "twist", "udder", "umbrella",
	"uncle", "unity", "update", "upgrade", "urban", "usual", "utility", "vacant",
	"vacuum", "valley", "value", "valve", "vanilla", "vapor", "variety", "vase",
	"vault", "vector", "velvet", "vendor", "venture", "venue", "verdict", "verse",
	"vessel", "vest", "veteran", "vial", "video", "vigor", "village", "vine",
	"vintage", "vinyl", "viola", "violin", "viper", "virus", "vista", "vitamin",
	"vivid", "vocal", "voice", "volcano", "volume", "vote", "voucher", "vowel",
	"voyage", "wagon", "waist", "waiter", "walnut", "walrus", "wand", "wander",
	"warden", "wardrobe", "warehouse", "warm", "warp", "wasp", "watch", "water",
	"waterfall", "wave", "wax", "weak", "wealth", "weapon", "weasel", "weather",
	"weave", "wedge", "weed", "week", "weigh", "weird", "welcome", "weld",
	"west", "whale", "wheat", "wheel", "where", "whip", "whirl", "whisk",
	"whistle", "white", "whole", "wide", "width", "wild", "willow", "win",
	"wind", "window", "wine", "wing", "wink", "winter", "wire", "wisdom",
	"wise", "wish", "witness", "wizard", "wolf", "wonder", "wood", "wool",
	"word", "work", "world", "worm", "worth", "wound", "wrap", "wreath",
	"wrench", "wrist", "write", "wrong", "yacht", "yard", "yarn", "year",
	"yellow", "yogurt", "yolk", "zebra", "zinc", "zone", "zoom",
}

// passphraseWordsByLength 是按长度升序排列的单词表。
//
// 用来在生成时快速筛出「放得下的候选单词」。
var passphraseWordsByLength = func() []string {
	out := make([]string, len(passphraseWords))
	copy(out, passphraseWords)
	sort.SliceStable(out, func(i, j int) bool {
		return len(out[i]) < len(out[j])
	})
	return out
}()

// passphraseSeparators 是单词之间的分隔符。
var passphraseSeparators = []string{"-", ".", "_"}

// generatePassphrases 生成 count 个可发音口令。
//
// 每个口令独立生成；响应里的熵取**所有口令中最小的**那个，
// 保证它是保守值。
func generatePassphrases(ctx context.Context, req *SecretGenRequest) (tools.Result, error) {
	secrets := make([]string, 0, req.Count)
	entropy := 0.0
	for i := 0; i < req.Count; i++ {
		text, bits, err := generatePassphrase(ctx, req)
		if err != nil {
			return tools.Result{}, err
		}
		if i == 0 || bits < entropy {
			entropy = bits
		}
		secrets = append(secrets, text)
	}

	return tools.Result{Data: SecretGenResult{
		Secrets:       secrets,
		Text:          joinSecrets(secrets, req.Separator),
		Mode:          SecretModePassphrase,
		EntropyBits:   entropy,
		EntropyMethod: EntropyMethodPassphrase,
		// 可发音口令不使用字符池，也不套策略模板。
		Template: "",
		Charsets: []string{},
		// 熵来自单词表，不来自字符池大小。
		RequireEachClass: false,
		PoolSize:         0,
		Length:           req.Length,
		Count:            req.Count,
		Encoding:         "",
		EncodedLength:    0,
		Purpose:          "",
	}}, nil
}

// generatePassphrase 生成一个可发音口令，并给出它的**实际**熵。
//
// 口令由若干常见单词加数字与符号拼成；熵主要来自**单词数量**
// 而不是字符集大小。
//
// 熵按**实际构造**用链式法则计算：
//
//   - 每个单词从「长度放得下的候选集」里等概率选出，
//     贡献 log2(候选集大小) bit；
//   - 追加的每个数字贡献 log2(数字池大小) bit；
//   - 追加的每个符号贡献 log2(符号池大小) bit；
//   - 分隔符是固定值，不贡献熵。
//
// 单词**不会被截断**：放不下就不放那个位置，口令里永远是完整单词。
// 因此熵**不再**按字符池大小 × 长度估算——那会把 3 个单词的口令
// 夸大成上百 bit。
func generatePassphrase(ctx context.Context, req *SecretGenRequest) (string, float64, error) {
	words := req.WordCount
	if words == 0 {
		words = DefaultWordCount
	}

	separator := passphraseSeparators[0]
	if req.WordSeparator != "" {
		separator = req.WordSeparator
	}

	// 补位用的数字与符号池：同样要应用「排除易混字符」与「额外排除字符」。
	digits := removeRunes(dedupeRunes(charsetDigitChars), req.ExcludeChars)
	if req.ExcludeAmbiguous {
		digits = removeRunes(digits, ambiguousChars)
	}
	symbols := removeRunes(dedupeRunes(charsetSymbolChars), req.ExcludeChars)
	if req.ExcludeAmbiguous {
		symbols = removeRunes(symbols, ambiguousChars)
	}

	parts := make([]string, 0, words)
	entropy := 0.0
	used := 0

	for i := 0; i < words; i++ {
		sepLen := 0
		if i > 0 {
			sepLen = len(separator)
		}
		// 只考虑放得下的单词：保证口令里的单词是完整的。
		count := passphraseCandidateCount(req.Length - used - sepLen)
		if count == 0 {
			break
		}
		idx, err := cryptosvc.RandomIndex(ctx, count)
		if err != nil {
			return "", 0, err
		}
		word := passphraseWordsByLength[idx]
		parts = append(parts, word)
		entropy += math.Log2(float64(count))
		used += sepLen + len(word)
	}

	out := strings.Join(parts, separator)

	// 补足到目标长度：先追加数字，再追加符号。
	for len(out) < req.Length && len(digits) > 0 {
		r, err := pick(ctx, digits)
		if err != nil {
			return "", 0, err
		}
		out += string(r)
		entropy += math.Log2(float64(len(digits)))
	}
	for len(out) < req.Length && len(symbols) > 0 {
		r, err := pick(ctx, symbols)
		if err != nil {
			return "", 0, err
		}
		out += string(r)
		entropy += math.Log2(float64(len(symbols)))
	}

	return out, entropy, nil
}

// passphraseCandidateCount 返回长度不超过 maxLen 的单词个数。
//
// 词表按长度升序排列，因此可以直接二分出前缀长度。
func passphraseCandidateCount(maxLen int) int {
	return sort.Search(len(passphraseWordsByLength), func(i int) bool {
		return len(passphraseWordsByLength[i]) > maxLen
	})
}
