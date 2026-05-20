package constants

// The constants in this file represent the different attributes of a MatchmakeSession

// Attribs[0]
const (
	// This value represents the player choosing "I can't decide!", and is also the value used in the Coliseum / friend rooms
	Area_Unspecified uint32 = iota
	Area_Woodlands
	Area_Riverside
	Area_Volcano
	Area_IceCavern
	Area_Fortress
	Area_Dunes
	Area_Ruins
	Area_SkyRealm
	Area_DenOfTrials

	// AreaString_Unspecified indicates to browse sessions whose area hasn't been decided yet
	AreaString_Unspecified = "0"
	AreaString_Woodlands   = "1"
	AreaString_Riverside   = "2"
	AreaString_Volcano     = "3"
	AreaString_IceCavern   = "4"
	AreaString_Fortress    = "5"
	AreaString_Dunes       = "6"
	AreaString_Ruins       = "7"
	AreaString_SkyRealm    = "8"
	AreaString_DenOfTrials = "9"
)

// Attribs[1]
const (
	BonusChallenges_Yes         uint32 = 0
	BonusChallenges_No          uint32 = 1
	BonusChallenges_Unspecified uint32 = 1
)

// Attribs[2]
const (
	// Initial version of the game. This version lacks the free content that was added in Ver 2.0.0.
	GameVersion_1_0_0 uint32 = iota
	// The first update, which added two new outfits and a 9th area (Den of Trials). The outfits are backwards-incompatible and may cause desyncs if used with Ver 1.0.0.
	GameVersion_2_0_0
	// The final update, which added the hero point system and a way for the Bear Minimum to gain power from it. This outfit is backwards-incompatible and may cause desyncs if used with earlier versions of the game.
	GameVersion_2_1_0

	// Initial version of the game. This version lacks the free content that was added in Ver 2.0.0.
	GameVersionString_1_0_0 = "0"
	// The first update, which added two new outfits and a 9th area (Den of Trials). The outfits are backwards-incompatible and may cause desyncs if used with Ver 1.0.0.
	GameVersionString_2_0_0 = "1"
	// The final update, which added the hero point system and a way for the Bear Minimum to gain power from it. This outfit is backwards-incompatible and may cause desyncs if used with earlier versions of the game.
	GameVersionString_2_1_0 = "2"
)

// Attribs[4]
const (
	GameRegion_Japan   uint32 = 0
	GameRegion_America uint32 = 1
	GameRegion_Europe  uint32 = 2
	GameRegion_Korea   uint32 = 4
	GameRegion_Taiwan  uint32 = 5

	GameRegionString_Japan   = "0"
	GameRegionString_America = "1"
	GameRegionString_Europe  = "2"
	GameRegionString_Korea   = "4"
	GameRegionString_Taiwan  = "5"

	GameRegionString_EuropeOrAmerica = "1,2"
)

// Attribs[5]
const (
	// This value is used when browsing friend rooms, and in versions prior to 2.1.0
	AdventuringStyle_Unspecified uint32 = 0
	// This value indicates: Take it slow (UK English), I'm slow and steady (US English), A budding/newbie hero (Coliseum)
	AdventuringStyle_Novice uint32 = 0
	// This value indicates: Keep it brisk (UK English), I'm swift as an arrow (US English), An expert/veteran hero (Coliseum)
	AdventuringStyle_Expert uint32 = 1
)
