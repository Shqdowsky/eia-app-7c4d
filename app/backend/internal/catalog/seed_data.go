package catalog

type seedGame struct {
	name        string
	platform    string
	genre       string
	releaseDate string
}

const (
	steam       = "Steam"
	xbox        = "Xbox"
	playStation = "PlayStation"
	nintendo    = "Nintendo"
	eaApp       = "EA App"
	epicGames   = "Epic Games"

	action     = "Action"
	adventure  = "Adventure"
	rpg        = "RPG"
	shooter    = "Shooter"
	strategy   = "Strategy"
	simulation = "Simulation"
	sports     = "Sports"
	racing     = "Racing"
	puzzle     = "Puzzle"
	indie      = "Indie"
)

var seedRegions = []string{regionGlobal, regionEurope, regionUS}

// Invented names, not real companies.
var sellerNames = []string{
	"KeyHarbor", "PixelVault", "LootLantern", "NovaKeys", "QuestCrate",
	"GameGrove", "ByteBazaar", "CipherCart", "RespawnDepot",
}

var seedGames = []seedGame{
	{"The Witcher 3: Wild Hunt", steam, rpg, "2015-05-19"},
	{"Cyberpunk 2077", steam, rpg, "2020-12-10"},
	{"Elden Ring", steam, rpg, "2022-02-25"},
	{"Baldur's Gate 3", steam, rpg, "2023-08-03"},
	{"Red Dead Redemption 2", steam, adventure, "2019-12-05"},
	{"Grand Theft Auto V", steam, action, "2015-04-14"},
	{"Counter-Strike: Source", steam, shooter, "2004-11-01"},
	{"Half-Life 2", steam, shooter, "2004-11-16"},
	{"Half-Life: Alyx", steam, shooter, "2020-03-23"},
	{"Portal 2", steam, puzzle, "2011-04-19"},
	{"Left 4 Dead 2", steam, shooter, "2009-11-17"},
	{"Sid Meier's Civilization VI", steam, strategy, "2016-10-21"},
	{"Total War: Warhammer III", steam, strategy, "2022-02-17"},
	{"Crusader Kings III", steam, strategy, "2020-09-01"},
	{"Hearts of Iron IV", steam, strategy, "2016-06-06"},
	{"Stellaris", steam, strategy, "2016-05-09"},
	{"Age of Empires IV", steam, strategy, "2021-10-28"},
	{"XCOM 2", steam, strategy, "2016-02-05"},
	{"RimWorld", steam, simulation, "2018-10-17"},
	{"Cities: Skylines", steam, simulation, "2015-03-10"},
	{"Euro Truck Simulator 2", steam, simulation, "2012-10-18"},
	{"Stardew Valley", steam, indie, "2016-02-26"},
	{"Terraria", steam, indie, "2011-05-16"},
	{"Hollow Knight", steam, indie, "2017-02-24"},
	{"Celeste", steam, indie, "2018-01-25"},
	{"Hades", steam, indie, "2020-09-17"},
	{"Dead Cells", steam, indie, "2018-08-07"},
	{"Vampire Survivors", steam, indie, "2022-10-20"},
	{"Slay the Spire", steam, strategy, "2019-01-23"},
	{"Disco Elysium", steam, rpg, "2019-10-15"},
	{"Divinity: Original Sin 2", steam, rpg, "2017-09-14"},
	{"Monster Hunter: World", steam, action, "2018-08-09"},
	{"Sekiro: Shadows Die Twice", steam, action, "2019-03-22"},
	{"Dark Souls III", steam, rpg, "2016-04-12"},
	{"Resident Evil 4", steam, action, "2023-03-24"},
	{"Resident Evil Village", steam, action, "2021-05-07"},
	{"Devil May Cry 5", steam, action, "2019-03-08"},
	{"Doom Eternal", steam, shooter, "2020-03-20"},
	{"The Talos Principle", steam, puzzle, "2014-12-11"},
	{"The Witness", steam, puzzle, "2016-01-26"},
	{"Baba Is You", steam, puzzle, "2019-03-13"},
	{"Subnautica", steam, adventure, "2018-01-23"},
	{"Firewatch", steam, adventure, "2016-02-09"},
	{"Outer Wilds", steam, adventure, "2020-06-18"},

	{"Halo Infinite", xbox, shooter, "2021-12-08"},
	{"Halo: The Master Chief Collection", xbox, shooter, "2014-11-11"},
	{"Gears 5", xbox, shooter, "2019-09-10"},
	{"Gears of War 4", xbox, shooter, "2016-10-11"},
	{"Forza Horizon 5", xbox, racing, "2021-11-09"},
	{"Forza Horizon 4", xbox, racing, "2018-10-02"},
	{"Forza Motorsport", xbox, racing, "2023-10-10"},
	{"Starfield", xbox, rpg, "2023-09-06"},
	{"Fallout 4", xbox, rpg, "2015-11-10"},
	{"The Elder Scrolls V: Skyrim", xbox, rpg, "2011-11-11"},
	{"Sea of Thieves", xbox, adventure, "2018-03-20"},
	{"Grounded", xbox, adventure, "2022-09-27"},
	{"Microsoft Flight Simulator", xbox, simulation, "2020-08-18"},
	{"Ori and the Will of the Wisps", xbox, indie, "2020-03-11"},
	{"Cuphead", xbox, indie, "2017-09-29"},
	{"Psychonauts 2", xbox, adventure, "2021-08-25"},
	{"State of Decay 2", xbox, action, "2018-05-22"},
	{"Quantum Break", xbox, action, "2016-04-05"},
	{"Call of Duty: Modern Warfare III", xbox, shooter, "2023-11-10"},
	{"Diablo IV", xbox, rpg, "2023-06-05"},
	{"Assassin's Creed Valhalla", xbox, action, "2020-11-10"},
	{"Far Cry 6", xbox, shooter, "2021-10-07"},
	{"Tekken 8", xbox, action, "2024-01-26"},
	{"Hi-Fi Rush", xbox, action, "2023-01-25"},
	{"NBA 2K24", xbox, sports, "2023-09-08"},

	{"God of War Ragnarök", playStation, action, "2022-11-09"},
	{"God of War", playStation, action, "2018-04-20"},
	{"Marvel's Spider-Man 2", playStation, action, "2023-10-20"},
	{"Marvel's Spider-Man: Miles Morales", playStation, action, "2020-11-12"},
	{"The Last of Us Part I", playStation, adventure, "2022-09-02"},
	{"The Last of Us Part II", playStation, adventure, "2020-06-19"},
	{"Uncharted 4: A Thief's End", playStation, adventure, "2016-05-10"},
	{"Horizon Zero Dawn", playStation, rpg, "2017-02-28"},
	{"Horizon Forbidden West", playStation, rpg, "2022-02-18"},
	{"Ghost of Tsushima", playStation, action, "2020-07-17"},
	{"Bloodborne", playStation, rpg, "2015-03-24"},
	{"Demon's Souls", playStation, rpg, "2020-11-12"},
	{"Ratchet & Clank: Rift Apart", playStation, adventure, "2021-06-11"},
	{"Returnal", playStation, shooter, "2021-04-30"},
	{"Gran Turismo 7", playStation, racing, "2022-03-04"},
	{"Gran Turismo Sport", playStation, racing, "2017-10-17"},
	{"MLB The Show 23", playStation, sports, "2023-03-28"},
	{"Final Fantasy XVI", playStation, rpg, "2023-06-22"},
	{"Final Fantasy VII Rebirth", playStation, rpg, "2024-02-29"},
	{"Persona 5 Royal", playStation, rpg, "2020-03-31"},
	{"Astro Bot", playStation, adventure, "2024-09-06"},
	{"Sackboy: A Big Adventure", playStation, puzzle, "2020-11-12"},
	{"Tetris Effect", playStation, puzzle, "2018-11-09"},
	{"Until Dawn", playStation, adventure, "2015-08-25"},
	{"Street Fighter 6", playStation, action, "2023-06-02"},

	{"The Legend of Zelda: Breath of the Wild", nintendo, adventure, "2017-03-03"},
	{"The Legend of Zelda: Tears of the Kingdom", nintendo, adventure, "2023-05-12"},
	{"Super Mario Odyssey", nintendo, adventure, "2017-10-27"},
	{"Super Mario Bros. Wonder", nintendo, action, "2023-10-20"},
	{"Mario Kart 8 Deluxe", nintendo, racing, "2017-04-28"},
	{"Super Smash Bros. Ultimate", nintendo, action, "2018-12-07"},
	{"Animal Crossing: New Horizons", nintendo, simulation, "2020-03-20"},
	{"Pokémon Scarlet", nintendo, rpg, "2022-11-18"},
	{"Pokémon Legends: Arceus", nintendo, rpg, "2022-01-28"},
	{"Splatoon 3", nintendo, shooter, "2022-09-09"},
	{"Metroid Dread", nintendo, action, "2021-10-08"},
	{"Fire Emblem: Three Houses", nintendo, strategy, "2019-07-26"},
	{"Xenoblade Chronicles 3", nintendo, rpg, "2022-07-29"},
	{"Luigi's Mansion 3", nintendo, puzzle, "2019-10-31"},
	{"Kirby and the Forgotten Land", nintendo, adventure, "2022-03-25"},
	{"Pikmin 4", nintendo, strategy, "2023-07-21"},
	{"Nintendo Switch Sports", nintendo, sports, "2022-04-29"},
	{"Mario Strikers: Battle League", nintendo, sports, "2022-06-10"},
	{"Donkey Kong Country: Tropical Freeze", nintendo, action, "2018-05-04"},

	{"EA Sports FC 24", eaApp, sports, "2023-09-29"},
	{"EA Sports FC 25", eaApp, sports, "2024-09-27"},
	{"Madden NFL 24", eaApp, sports, "2023-08-18"},
	{"F1 23", eaApp, racing, "2023-06-16"},
	{"Need for Speed Unbound", eaApp, racing, "2022-12-02"},
	{"Need for Speed Heat", eaApp, racing, "2019-11-08"},
	{"Battlefield 2042", eaApp, shooter, "2021-11-19"},
	{"Battlefield V", eaApp, shooter, "2018-11-20"},
	{"Titanfall 2", eaApp, shooter, "2016-10-28"},
	{"Star Wars Jedi: Survivor", eaApp, action, "2023-04-28"},
	{"Mass Effect Legendary Edition", eaApp, rpg, "2021-05-14"},
	{"Dragon Age: The Veilguard", eaApp, rpg, "2024-10-31"},
	{"The Sims 4", eaApp, simulation, "2014-09-02"},
	{"It Takes Two", eaApp, adventure, "2021-03-26"},
	{"Dead Space", eaApp, action, "2023-01-27"},
	{"Unravel Two", eaApp, puzzle, "2018-06-09"},
	{"Command & Conquer Remastered Collection", eaApp, strategy, "2020-06-05"},

	{"Alan Wake 2", epicGames, adventure, "2023-10-27"},
	{"Rocket League", epicGames, sports, "2015-07-07"},
	{"Borderlands 3", epicGames, shooter, "2019-09-13"},
	{"Tiny Tina's Wonderlands", epicGames, shooter, "2022-03-25"},
	{"Control", epicGames, action, "2019-08-27"},
	{"Hitman 3", epicGames, action, "2021-01-20"},
	{"Satisfactory", epicGames, simulation, "2019-03-19"},
	{"Anno 1800", epicGames, strategy, "2019-04-16"},
	{"The Crew Motorfest", epicGames, racing, "2023-09-14"},
	{"Kingdom Hearts III", epicGames, rpg, "2021-03-30"},
	{"Dead Island 2", epicGames, action, "2023-04-21"},
	{"Sifu", epicGames, indie, "2022-02-08"},
	{"Untitled Goose Game", epicGames, puzzle, "2019-09-20"},
	{"Fall Guys", epicGames, indie, "2020-08-04"},
}

const (
	typeGame         = "Game"
	typeDLC          = "DLC"
	typeSoftware     = "Software"
	typeGamePoints   = "Game points"
	typeEGiftCard    = "eGift Cards"
	typeGamingECard  = "Gaming eCards"
	typeSubscription = "Subscription"
	typeTopUp        = "Direct Top-up"

	windows = "Windows"
	mac     = "Mac"
	linux   = "Linux"
)

// seedItem is a product that is not a full game. Platform and genre can be empty.
type seedItem struct {
	seedGame
	productType      string
	operatingSystems []string
}

var seedItems = []seedItem{
	{seedGame{"The Witcher 3: Wild Hunt - Blood and Wine", steam, rpg, "2016-05-31"}, typeDLC, []string{windows}},
	{seedGame{"Cyberpunk 2077: Phantom Liberty", steam, rpg, "2023-09-26"}, typeDLC, []string{windows, mac}},
	{seedGame{"Elden Ring: Shadow of the Erdtree", steam, rpg, "2024-06-21"}, typeDLC, []string{windows}},
	{seedGame{"Sid Meier's Civilization VI: Gathering Storm", steam, strategy, "2019-02-14"}, typeDLC, []string{windows, mac, linux}},
	{seedGame{"The Sims 4: Seasons", eaApp, simulation, "2018-06-22"}, typeDLC, []string{windows, mac}},

	{seedGame{"Windows 11 Home", "", "", "2021-10-05"}, typeSoftware, []string{windows}},
	{seedGame{"Windows 11 Pro", "", "", "2021-10-05"}, typeSoftware, []string{windows}},
	{seedGame{"Microsoft Office 2021 Professional Plus", "", "", "2021-10-05"}, typeSoftware, []string{windows}},
	{seedGame{"Microsoft Office 2021 Home and Student", "", "", "2021-10-05"}, typeSoftware, []string{windows, mac}},
	{seedGame{"CorelDRAW Graphics Suite", "", "", "2023-03-07"}, typeSoftware, []string{windows, mac}},

	{seedGame{"EA Sports FC 25 Points", eaApp, "", "2024-09-27"}, typeGamePoints, nil},
	{seedGame{"Fortnite V-Bucks", epicGames, "", "2017-07-21"}, typeGamePoints, nil},
	{seedGame{"Apex Legends Coins", eaApp, "", "2019-02-04"}, typeGamePoints, nil},
	{seedGame{"Call of Duty Points", xbox, "", "2019-10-25"}, typeGamePoints, nil},

	{seedGame{"Amazon Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Netflix Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Spotify Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Apple Gift Card", "", "", "2020-08-01"}, typeEGiftCard, nil},
	{seedGame{"Google Play Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Uber Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Uber Eats Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Starbucks Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"IKEA Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Zalando Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Airbnb Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Decathlon Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"H&M Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Nike Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"eBay Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},
	{seedGame{"Sephora Gift Card", "", "", "2015-01-01"}, typeEGiftCard, nil},

	{seedGame{"Steam Wallet Gift Card", steam, "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"PlayStation Store Gift Card", playStation, "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Xbox Gift Card", xbox, "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Nintendo eShop Card", nintendo, "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Epic Games Gift Card", epicGames, "", "2018-12-06"}, typeGamingECard, nil},
	{seedGame{"Blizzard Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Riot Games Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Razer Gold Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Ubisoft Store Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"GOG.com Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Roblox Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Minecraft Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Twitch Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Discord Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Humble Bundle Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},
	{seedGame{"Green Man Gaming Gift Card", "", "", "2015-01-01"}, typeGamingECard, nil},

	{seedGame{"Xbox Game Pass Ultimate", xbox, "", "2019-06-09"}, typeSubscription, nil},
	{seedGame{"PlayStation Plus", playStation, "", "2010-06-29"}, typeSubscription, nil},
	{seedGame{"Nintendo Switch Online", nintendo, "", "2018-09-18"}, typeSubscription, nil},
	{seedGame{"EA Play", eaApp, "", "2014-07-30"}, typeSubscription, nil},

	{seedGame{"Mobile Legends Diamonds", "", "", "2016-07-14"}, typeTopUp, nil},
	{seedGame{"Free Fire Diamonds", "", "", "2017-12-04"}, typeTopUp, nil},
	{seedGame{"PUBG Mobile UC", "", "", "2018-03-19"}, typeTopUp, nil},
	{seedGame{"Genshin Impact Genesis Crystals", "", "", "2020-09-28"}, typeTopUp, nil},
}

// The owner supplies the image files in app/frontend/public/banners/.
var seedBanners = []seedBanner{
	{"Top Steam deals", "/banners/banner-1.jpg", "/banners/banner-1-thumb.jpg", "/store?platform=Steam&sort=price_asc"},
	{"Best RPG games", "/banners/banner-2.jpg", "/banners/banner-2-thumb.jpg", "/store?genre=RPG"},
	{"Gift cards for every platform", "/banners/banner-3.jpg", "/banners/banner-3-thumb.jpg", "/store?product_type=Gaming%20eCards"},
	{"Fresh releases", "/banners/banner-4.jpg", "/banners/banner-4-thumb.jpg", "/store?product_type=Game&sort=newest"},
}
