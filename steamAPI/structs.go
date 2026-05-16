package steamapi

import(
	"github.com/MyLittlePico/cs-helper/internal/database"
)

type InvJson struct{
	Assets []struct {
		Assetid    string `json:"assetid"`
		Classid    string `json:"classid"`
		Instanceid string `json:"instanceid"`
	} `json:"assets"`

	Descriptions []struct {
		Classid         string `json:"classid"`
		Instanceid      string `json:"instanceid"`

		Name           string `json:"name"`

		Tags                        []struct {
			Category              string `json:"category"`
			LocalizedTagName      string `json:"localized_tag_name"`
		} `json:"tags"`

	} `json:"descriptions"`
	
	AssetProperties []struct {
		Assetid         string `json:"assetid"`
		AssetProperties []struct {
			Propertyid  int    `json:"propertyid"`
			IntValue    string `json:"int_value,omitempty"`
			FloatValue  string `json:"float_value,omitempty"`
			StringValue string `json:"string_value,omitempty"`
		} `json:"asset_properties"`
	} `json:"asset_properties"`

}

type CS2Inv struct{
	Assets map[int64] struct{
		ClassId    int64
		InstanceId int64
	}

	Descriptions map[int64]struct{
		ItemName string
		CollectionName string
		Category	database.TCategory
		Quality	database.TQuality
		Exterior	database.TExterior
	}
	
	AssetProperties map[int64]struct{
		FloatValue	float32
	}

}


