// Names and order follow docs/eneba-categories.md (menu.test.ts compares the two).
// `query` is the store page's query string, with values the backend knows ('' is no filter).
// An item with neither `query` nor `items` has no matching store filter yet.
export interface Category {
	name: string;
	query?: string;
	items?: Category[];
}

const link = (name: string, query?: string): Category => ({ name, query });
const group = (name: string, items: Category[]): Category => ({ name, items });
const unmatched = (...names: string[]) => names.map((name) => link(name));

// "Under €10" entries, then "€50 and more". Prices in the query are cents.
const byPrice = (noun: string, query: string, euros: number[]) => [
	...euros.map((limit) => link(`${noun} under €${limit}`, `${query}&price_max=${limit * 100}`)),
	link(`${noun} for €50 and more`, `${query}&price_min=5000`),
];

const GAMES = 'product_type=Game';
const ECARDS = 'product_type=Gaming eCards';
const EGIFT = 'product_type=eGift Cards';
const POINTS = 'product_type=Game points';
const PSN = 'platform=PlayStation';
const XBOX = 'platform=Xbox';
const NINTENDO = 'platform=Nintendo';

const games = group('Games', [
	link('All offers', GAMES),
	link('Cheap Steam games', `${GAMES}&platform=Steam&sort=price_asc`),
	// Popularity is the store's default sort.
	link('Trending now', GAMES),
	group('Platforms', [
		link('All offers', GAMES),
		link('Steam Games', `${GAMES}&platform=Steam`),
		link('PSN Games', `${GAMES}&${PSN}`),
		link('Xbox Games', `${GAMES}&${XBOX}`),
		link('Nintendo Switch Games', `${GAMES}&${NINTENDO}`),
		link('Epic Games', `${GAMES}&platform=Epic Games`),
		// Origin is now the EA App.
		link('Origin Games', `${GAMES}&platform=EA App`),
		...unmatched('Ubisoft Connect Games', 'GOG Games', 'Battle.net Games', 'Upcoming Games'),
		link('DLCs', 'product_type=DLC'),
	]),
	group('Popular Genres', [
		...unmatched('Singleplayer', 'Multiplayer'),
		link('Action', `${GAMES}&genre=Action`),
		...unmatched('First Person', 'Third Person'),
		link('Simulation', `${GAMES}&genre=Simulation`),
		link('Sports', `${GAMES}&genre=Sports`),
		link('Co-Op'),
		link('FPS/TPS', `${GAMES}&genre=Shooter`),
		link('Adventure', `${GAMES}&genre=Adventure`),
		link('Strategy', `${GAMES}&genre=Strategy`),
		link('Racing', `${GAMES}&genre=Racing`),
	]),
	group('Niche Genres', [
		link('Indie', `${GAMES}&genre=Indie`),
		link('RPG', `${GAMES}&genre=RPG`),
		...unmatched('Bird View', 'Horror', 'Virtual Reality', 'Platform', 'Hack Slash', 'Fighting'),
		link('Puzzle', `${GAMES}&genre=Puzzle`),
		...unmatched('MMO', 'Point-Click', 'Arcade'),
	]),
	group('Skins & Bundles', unmatched('Fortnite Bundles', 'Fortnite Skins', 'CoD Skins', 'Roblox Skins', 'CS2 (CSGO) Skins')),
	group('Discover by price', byPrice('Games', GAMES, [1, 2, 5, 10, 25, 50])),
]);

const gamingCards = group('Gaming eCards', [
	link('All offers', ECARDS),
	group('PC Gift Cards', [
		link('All offers', `${ECARDS}&platform=Steam&platform=EA App&platform=Epic Games`),
		link('Steam Gift Cards', `${ECARDS}&platform=Steam`),
		...unmatched(
			'PaysafeCard Player Pass',
			'Fortnite V-Bucks',
			'Roblox Robux',
			'League of Legends',
			'Google Play Gift Cards',
			'Razer Gold Gift Cards',
			'Twitch Gift Cards',
			'Blizzard Gift Cards',
			'Game Time Cards',
			'Eneba Gift Cards',
		),
		link('EA Play', 'product_type=Subscription&platform=EA App'),
	]),
	group('Console Gift Cards', [
		link('PSN Gift Cards', `${ECARDS}&${PSN}`),
		link('Xbox Live Gift Cards', `${ECARDS}&${XBOX}`),
		link('Nintendo eShop Cards', `${ECARDS}&${NINTENDO}`),
	]),
	group('Gift cards by price', byPrice('Gift cards', ECARDS, [10, 25, 50])),
	group('Game Points', [
		link('All offers', POINTS),
		link('Origin game points', `${POINTS}&platform=EA App`),
		...unmatched(
			'Battle net game points',
			'FIFA FUT Points',
			'FC Points',
			'GTA Online Cash',
			'Valorant Points (Riot)',
			'Garena Free Fire Diamonds',
			'Mobile Legends Diamonds',
			'PUBG UC',
			'Apex Coins',
			'NBA VC',
			'Guild Wars 2 Gems',
			'CoD points',
			'Rainbow 6 Credits',
		),
	]),
]);

const eGiftCards = group('eGift Cards', [
	link('All offers', EGIFT),
	group('Popular eGift Cards', [
		link('All offers', EGIFT),
		...unmatched(
			'Eneba Gift Cards',
			'Razer Gold Gift Cards',
			'iTunes Gift Cards',
			'CS2 (CSGO) Skins',
			'Discord',
			'Tinder',
			'Spotify Gift Cards',
			'Amazon Gift Cards',
			'Google Play Gift Cards',
			'Wolt',
			'Netflix Gift Cards',
			'Meta Quest',
			'Zalando',
			'YouTube',
			'Voicemod',
		),
	]),
	group('Entertainment', unmatched('All offers', 'Music', 'Streaming')),
	group('Travel', unmatched('All offers', 'Hotels', 'Ridesharing')),
	group('Food', unmatched('Food / Restaurants', 'Uber Eats')),
	...unmatched('Shopping', 'VPN', 'Social Networks'),
	group('Gift cards by price', byPrice('Gift cards', EGIFT, [10, 25, 50])),
]);

const playStation = group('PSN', [
	link('All offers', PSN),
	group('PSN list', [
		link('All offers', PSN),
		link('PSN Games', `${GAMES}&${PSN}`),
		link('PSN Gift Cards', `${ECARDS}&${PSN}`),
		link('PS Plus Memberships', `product_type=Subscription&${PSN}`),
		link('PSN Game Points', `${POINTS}&${PSN}`),
		link('PSN DLCs', `product_type=DLC&${PSN}`),
	]),
	group('Gift cards by price', byPrice('Gift cards', `${ECARDS}&${PSN}`, [10, 25, 50])),
]);

const xbox = group('Xbox', [
	link('All offers', XBOX),
	group('Xbox list', [
		link('All offers', XBOX),
		link('Xbox Games', `${GAMES}&${XBOX}`),
		link('Xbox Live Gift Cards', `${ECARDS}&${XBOX}`),
		...unmatched('Xbox Live Gold', 'Xbox Game Pass Ultimate'),
		link('Xbox Live Memberships', `product_type=Subscription&${XBOX}`),
		link('Xbox Live Game Points', `${POINTS}&${XBOX}`),
		link('Xbox Live DLCs', `product_type=DLC&${XBOX}`),
		...unmatched('Xbox Game Pass PC', 'Xbox Game Pass Essential', 'Xbox Game Pass Premium'),
	]),
	group(
		'Memberships',
		unmatched('Game Pass 30', 'Game Pass 90', 'Game Pass PC 90', 'Game Pass Core 30', 'Game Pass Ult. 30', 'Game Pass Ult. 90'),
	),
	group('Gift cards by price', byPrice('Gift cards', `${ECARDS}&${XBOX}`, [10, 25, 50])),
	group('Games by price', byPrice('Games', `${GAMES}&${XBOX}`, [10, 25, 50])),
]);

const nintendo = group('Nintendo', [
	link('All offers', NINTENDO),
	group('Nintendo list', [
		link('All offers', NINTENDO),
		link('Nintendo Switch Games', `${GAMES}&${NINTENDO}`),
		link('Nintendo eShop Cards', `${ECARDS}&${NINTENDO}`),
		link('Nintendo Online Memberships', `product_type=Subscription&${NINTENDO}`),
	]),
	group('Discover by price', byPrice('Games', `${GAMES}&${NINTENDO}`, [25, 50])),
]);

export const categories: Category[] = [
	link('All offers', ''),
	// The store's only top-ups are mobile games.
	group('Mobile games', [
		link('All offers', 'product_type=Direct Top-up'),
		...unmatched(
			'PUBG UC',
			'Genshin Impact',
			'Marvel Rivals',
			'Wuthering Waves',
			'Zenless Zone Zero',
			'Honkai Star Rail',
			'Mobile Legends',
			'Free Fire',
			'Poppo',
			'Delta Force',
			'Blood Strike',
		),
	]),
	games,
	link('Steam Accounts'),
	gamingCards,
	eGiftCards,
	group(
		'E-money cards',
		unmatched('All offers', 'Rewarble', 'PaysafeCard', 'Transcash', 'Rewup', 'EvixCard', 'PCS', 'Flexepin', 'GCash'),
	),
	playStation,
	xbox,
	nintendo,
	group('Software', [
		link('All offers', 'product_type=Software'),
		...unmatched(
			'Windows 11',
			'Windows 10',
			'Microsoft Office',
			'Steam Software',
			'Avast',
			'Adobe',
			'ESET',
			'Bitdefender',
			'McAfee Total Protection',
			'McAfee AntiVirus',
			'Norton',
			'ExitLag',
			'CorelDRAW',
			'Surfshark VPN',
			'AVG',
			'Kaspersky',
			'Wondershare Dr.Fone',
			'Google Gemini',
			'NordVPN',
			'ChatGPT',
			'Other Software',
		),
	]),
	link('Mobile recharges'),
	group('eSIM', unmatched('All offers', 'Airalo', 'GigSky', 'Novyro')),
	link('Gift Guide'),
];
