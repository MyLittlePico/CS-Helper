package steamapi

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/MyLittlePico/cs-helper/internal/database"
)



func GetCS2InvMap(steamID int64) (CS2Inv, error){
	
	url := os.Getenv("INV_URL")
	url = fmt.Sprintf(url, steamID)
	
	resp, err := http.Get(url)
	if err != nil{
		return CS2Inv{}, err
	}
	defer resp.Body.Close()

	inv := new(InvJson)
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(inv); err != nil {
	    return CS2Inv{}, err
	}


	log.Printf("Get from: %s", url)
	cs2Inv := invJsonToAssetsMap(inv)
	return cs2Inv, nil
}


func invJsonToAssetsMap(inv *InvJson) CS2Inv{
	var cs2Inv CS2Inv

	assetMap := make(map[int64] struct{
		ClassId    int64
		InstanceId int64
	})

	descMap := make(map[int64]struct{
		ItemName string
		CollectionName string
		Category	database.TCategory
		Quality	database.TQuality
		Exterior	database.TExterior
	})

	propMap := make(map[int64]struct{
		FloatValue	float32
	})

	cs2Inv.Assets = assetMap
	cs2Inv.Descriptions = descMap
	cs2Inv.AssetProperties = propMap
	
	mappingAssets(inv ,cs2Inv)
	mappingDescriptions(inv ,cs2Inv)
	mappingProperties(inv ,cs2Inv)

	return cs2Inv
}

func mappingAssets(inv *InvJson, invMap CS2Inv){
	for _, asset := range inv.Assets{
		assetID, _ := strconv.ParseInt(asset.Assetid, 10, 64)
		classID, _ := strconv.ParseInt(asset.Classid, 10, 64)
		instanceID, _ := strconv.ParseInt(asset.Instanceid, 10, 64)
		
		
		// write to map 
		invMap.Assets[assetID] = struct{ClassId int64; InstanceId int64}{
			ClassId:	 classID,
			InstanceId: instanceID,
		}
	}
}

func mappingDescriptions(inv *InvJson, invMap CS2Inv){
	for _, desc := range inv.Descriptions{
		classID, _ := strconv.ParseInt(desc.Classid, 10, 64)
		itemName := desc.Name
		var collectionName string
		var category database.TCategory
		var quality  database.TQuality
		var exterior database.TExterior
		
		for _, tag := range desc.Tags{
			switch tag.Category{
			case "ItemSet":
				collectionName = tag.LocalizedTagName
			case "Quality":
				category = database.TCategory(tag.LocalizedTagName) 
			case "Rarity":
				quality = database.TQuality(tag.LocalizedTagName)
			case "Exterior":
				exterior = database.TExterior(tag.LocalizedTagName)
			}
		}
		if isCategoryValid(category)&&isQualityValid(quality)&& isExteriorValid(exterior){
			// write to map 
			invMap.Descriptions[classID] = struct{ItemName string; CollectionName string; Category database.TCategory; Quality database.TQuality; Exterior database.TExterior}{
				ItemName: itemName,
				CollectionName: collectionName,
				Category: category,
				Quality:  quality,
				Exterior: exterior,
			}
		}
	}
}

func mappingProperties(inv *InvJson, invMap CS2Inv){
	for _, prop := range inv.AssetProperties{
		assetId, _ := strconv.ParseInt(prop.Assetid, 10, 64)
		var floatValue float32

		for _, props := range prop.AssetProperties{
			if props.Propertyid == 2 {
				float64Value , _ := strconv.ParseFloat(props.FloatValue, 32)
				floatValue = float32(float64Value)
			}
		}

		if floatValue == 0.0{
			continue
		}

		// write to map 
		invMap.AssetProperties[assetId] = struct{FloatValue float32}{
			FloatValue: floatValue,
		}
	}
}

func isCategoryValid (c database.TCategory) bool{
	switch c {
	case database.TCategoryNormal:
		fallthrough
	case database.TCategoryStatTrak:
		return true
	default:
		return false
	}
}
func isQualityValid (q database.TQuality) bool{
	switch q{
	case database.TQualityConsumerGrade:
		fallthrough
	case database.TQualityIndustrialGrade:
		fallthrough
	case database.TQualityMilSpecGrade:
		fallthrough
	case database.TQualityRestricted:
		fallthrough
	case database.TQualityClassified:
		fallthrough
	case database.TQualityCovert:
		return true
	default:
		return false
	}
}
func isExteriorValid (e database.TExterior) bool{
	switch e{
	case database.TExteriorFactoryNew:
		fallthrough
	case database.TExteriorMinimalWear:
		fallthrough
	case database.TExteriorFieldTested:
		fallthrough
	case database.TExteriorWellWorn:
		fallthrough
	case database.TExteriorBattleScarred:
		return true
	default:
		return false
	}
}

