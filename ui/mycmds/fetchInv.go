package mycmds

import (
	"context"
	"log"
	
	tea "charm.land/bubbletea/v2"
	"github.com/MyLittlePico/cs-helper/internal/database"
	"github.com/MyLittlePico/cs-helper/steamAPI"
)

type FetchSteamInvMsg struct {
	Msg string
}
	
func FetchSteamInv(db *database.Queries, steamID int64) tea.Msg{
	inv, err := steamapi.GetCS2InvMap(steamID)
	if err != nil{
		log.Printf("There's been an error:%s", err)
		return FetchSteamInvMsg{Msg: "Fetch Inv Failed",}
	}
	
	err = assetsToDB(db, steamID ,inv.Assets)
	if err != nil{
		log.Printf("There's been an error:%s", err)
		return FetchSteamInvMsg{Msg: "Insert assets Failed",}
	}
	err = descToDB(db, inv.Descriptions)
	if err != nil{
		log.Printf("There's been an error:%s", err)
		return FetchSteamInvMsg{Msg: "Insert descs Failed",}
	}
	err = assetPropsToDB(db, inv.AssetProperties)
	if err != nil{
		log.Printf("There's been an error:%s", err)
		return FetchSteamInvMsg{Msg: "Insert props Failed",}
	}

	return FetchSteamInvMsg{Msg: "Fetch Inv Successed",}
}

func assetsToDB(db *database.Queries, steamID int64, assets map[int64]struct{ClassId int64; InstanceId int64}) error{
	assetIds    := make([]int64,0)
	classIds    := make([]int64,0)
	instanceIds := make([]int64,0)
	steamIds    := make([]int64,0)
	inStorages  := make([]bool,0)
	for assetID, datas := range assets{
		assetIds = append(assetIds, assetID)
		classIds = append(classIds, datas.ClassId)
		instanceIds = append(instanceIds, datas.InstanceId)
		steamIds = append(steamIds, steamID)
		inStorages = append(inStorages, false)
	}
	err := db.InsertAssets(context.Background(), database.InsertAssetsParams{
		AssetIds: assetIds,
		ClassIds: classIds,
		InstanceIds: instanceIds,
		SteamIds: steamIds,
		InStorages: inStorages,
	})
	if err != nil {
		return err 
	}

	return nil
}

func descToDB(db *database.Queries, descs map[int64]struct{ItemName string; CollectionName string; Category database.TCategory; Quality database.TQuality; Exterior database.TExterior}) error{
	classIds        := make([]int64,0)
	itemNames       := make([]string,0)
	collectionNames := make([]string,0)
	categories      := make([]database.TCategory,0)
	qualities       := make([]database.TQuality,0)
	exteriors       := make([]database.TExterior,0)
	
	for classID, datas := range descs{
		classIds = append(classIds, classID)
		itemNames = append(itemNames, datas.ItemName)
		collectionNames = append(collectionNames, datas.CollectionName)
		categories = append(categories, datas.Category)
		qualities = append(qualities, datas.Quality)
		exteriors = append(exteriors, datas.Exterior)
	}
	err := db.InsertDescriptions(context.Background(), database.InsertDescriptionsParams{
		ClassIds: classIds,
		ItemNames: itemNames,
		CollectionNames: collectionNames,
		Categories: categories,
		Qualities: qualities,
		Exteriors: exteriors,
	})
	if err != nil {
		return err 
	}

	return nil
}

func assetPropsToDB(db *database.Queries, props map[int64]struct{FloatValue float32}) error{
	assetIds    := make([]int64,0)
	floatValues := make([]float32,0)
	for assetID, datas := range props{
		assetIds = append(assetIds, assetID)
		floatValues= append(floatValues, datas.FloatValue)
	}
	err := db.InsertProperties(context.Background(), database.InsertPropertiesParams{
		AssetIds: assetIds,
		FloatValues: floatValues,
	})
	if err != nil {
		return err 
	}
	
	return nil
}

