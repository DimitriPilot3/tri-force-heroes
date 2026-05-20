package nex

import (
	"crypto/rand"
	"encoding/binary"
	"strings"

	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	common_globals "github.com/PretendoNetwork/nex-protocols-common-go/v2/globals"
	common_match_making "github.com/PretendoNetwork/nex-protocols-common-go/v2/match-making"
	common_match_making_ext "github.com/PretendoNetwork/nex-protocols-common-go/v2/match-making-ext"
	common_matchmake_extension "github.com/PretendoNetwork/nex-protocols-common-go/v2/matchmake-extension"
	common_nat_traversal "github.com/PretendoNetwork/nex-protocols-common-go/v2/nat-traversal"
	common_secure "github.com/PretendoNetwork/nex-protocols-common-go/v2/secure-connection"
	//common_utility "github.com/PretendoNetwork/nex-protocols-common-go/v2/utility"
	match_making "github.com/PretendoNetwork/nex-protocols-go/v2/match-making"
	match_making_ext "github.com/PretendoNetwork/nex-protocols-go/v2/match-making-ext"
	match_making_types "github.com/PretendoNetwork/nex-protocols-go/v2/match-making/types"
	matchmake_extension "github.com/PretendoNetwork/nex-protocols-go/v2/matchmake-extension"
	nat_traversal "github.com/PretendoNetwork/nex-protocols-go/v2/nat-traversal"
	secure "github.com/PretendoNetwork/nex-protocols-go/v2/secure-connection"
	utility "github.com/PretendoNetwork/nex-protocols-go/v2/utility"
	"github.com/PretendoNetwork/tri-force-heroes/constants"
	"github.com/PretendoNetwork/tri-force-heroes/database"
	"github.com/PretendoNetwork/tri-force-heroes/globals"
)

func isUnspecifiedArea(area string) bool {
	return area == "" || area == "0" || strings.HasPrefix(area, "0,")
}

// * This custom handler may edit the session search criteria(s) before they are processed by BrowseMatchmakeSession / AutoMatchmakeWithParam_Postpone / AutoMatchmakeWithSearchCriteria_Postpone
func cleanupMatchmakeSessionSearchCriterias(searchCriterias types.List[match_making_types.MatchmakeSessionSearchCriteria]) {

	for _, searchCriteria := range searchCriterias {
		area := string(searchCriteria.Attribs[0])
		region := string(searchCriteria.Attribs[4])

		switch {
		case searchCriteria.MatchmakeSystemType == "2": /* match_making_constants.MatchmakeSystemTypeStringFriends */
			// Do not enforce region lock in friend rooms
			searchCriteria.Attribs[4] = ""

		case searchCriteria.GameMode == constants.GameModeString_Coliseum:
			// Do not enforce region lock in the Coliseum
			searchCriteria.Attribs[4] = ""

		// In areas where the 4th level features automated dialogue (Fortress and Sky Realm), even if the player chose "I can't decide!",
		// allow EUR and USA regions to be matched together. Region lock remains enforced in other regions.
		case area == constants.AreaString_Fortress || area == constants.AreaString_SkyRealm || isUnspecifiedArea(area):
			if region == constants.GameRegionString_America || region == constants.GameRegionString_Europe {
				searchCriteria.Attribs[4] = constants.GameRegionString_EuropeOrAmerica
			}

		default:
			// Do not enforce region lock in the remaining areas
			searchCriteria.Attribs[4] = ""
		}
	}
}

// * This custom handler may edit the matchmake session before it is processed by AutoMatchmake_Postpone
//
// I have never seen the game use AutoMatchmake_Postpone, personally
func cleanupSearchMatchmakeSessionHandler(matchmakeSession *match_making_types.MatchmakeSession) {
	globals.Logger.Infof("(STUBBED) CleanupSearchMatchmakeSession called! (ID=%d / MatchmakeSystemType=%v / GameMode=%v / Attributes=%v",
		matchmakeSession.ID, matchmakeSession.MatchmakeSystemType, matchmakeSession.GameMode, matchmakeSession.Attributes)
}

func stubGetPlayingSession(err error, packet nex.PacketInterface, callID uint32, _ types.List[types.PID]) (*nex.RMCMessage, *nex.Error) {
	if err != nil {
		globals.Logger.Error(err.Error())
		return nil, nex.NewError(nex.ResultCodes.Core.InvalidArgument, "change_error")
	}

	connection := packet.Sender().(*nex.PRUDPConnection)
	endpoint := connection.Endpoint().(*nex.PRUDPEndPoint)

	lstPlayingSession := types.NewList[match_making_types.PlayingSession]()

	rmcResponseStream := nex.NewByteStreamOut(endpoint.LibraryVersions(), endpoint.ByteStreamSettings())

	lstPlayingSession.WriteTo(rmcResponseStream)

	rmcResponseBody := rmcResponseStream.Bytes()

	rmcResponse := nex.NewRMCSuccess(endpoint, rmcResponseBody)
	rmcResponse.ProtocolID = matchmake_extension.ProtocolID
	rmcResponse.MethodID = matchmake_extension.MethodGetPlayingSession
	rmcResponse.CallID = callID

	return rmcResponse, nil
}

func generateNEXUniqueIDHandler() uint64 {
	var uniqueID uint64

	err := binary.Read(rand.Reader, binary.BigEndian, &uniqueID)
	if err != nil {
		globals.Logger.Error(err.Error())
	}

	return uniqueID
}

func registerCommonSecureServerProtocols() {
	secureProtocol := secure.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(secureProtocol)
	commonSecureProtocol := common_secure.NewCommonProtocol(secureProtocol)
	commonSecureProtocol.CreateReportDBRecord = func(pid types.PID, reportID types.UInt32, reportData types.QBuffer) error {
		return nil
	}
	commonSecureProtocol.EnableInsecureRegister()

	matchmakingManager := common_globals.NewMatchmakingManager(globals.SecureEndpoint, database.Postgres)
	matchmakingManager.GetUserFriendPIDs = globals.GetUserFriendPIDs
	//utilityManager := common_globals.NewUtilityManager(globals.SecureEndpoint, database.Postgres)
	//utilityManager.GenerateNEXUniqueIDWithPassword = generateNEXUniqueIDHandler

	natTraversalProtocol := nat_traversal.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(natTraversalProtocol)
	common_nat_traversal.NewCommonProtocol(natTraversalProtocol)

	matchMakingProtocol := match_making.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(matchMakingProtocol)
	commonMatchMakingProtocol := common_match_making.NewCommonProtocol(matchMakingProtocol)
	commonMatchMakingProtocol.SetManager(matchmakingManager)

	utilityProtocol := utility.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(utilityProtocol)
	//commonUtilityProtocol := common_utility.NewCommonProtocol(utilityProtocol)
	//commonUtilityProtocol.SetManager(utilityManager)

	matchMakingExtProtocol := match_making_ext.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(matchMakingExtProtocol)
	commonMatchMakingExtProtocol := common_match_making_ext.NewCommonProtocol(matchMakingExtProtocol)
	commonMatchMakingExtProtocol.SetManager(matchmakingManager)

	matchmakeExtensionProtocol := matchmake_extension.NewProtocol()
	matchmakeExtensionProtocol.SetHandlerGetPlayingSession(stubGetPlayingSession)
	globals.SecureEndpoint.RegisterServiceProtocol(matchmakeExtensionProtocol)
	commonMatchmakeExtensionProtocol := common_matchmake_extension.NewCommonProtocol(matchmakeExtensionProtocol)
	commonMatchmakeExtensionProtocol.SetManager(matchmakingManager)

	commonMatchmakeExtensionProtocol.CleanupSearchMatchmakeSession = cleanupSearchMatchmakeSessionHandler
	commonMatchmakeExtensionProtocol.CleanupMatchmakeSessionSearchCriterias = cleanupMatchmakeSessionSearchCriterias
}
