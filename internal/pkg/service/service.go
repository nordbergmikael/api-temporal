package service

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/diwise/service-chassis/pkg/infrastructure/o11y/logging"
)

type Service interface {
	HandleNotification(ctx context.Context, body io.Reader) error
	QueryEntities(ctx context.Context, q map[string][]string) ([]Entity, error)
}

type service struct{}

func New(ctx context.Context) Service {
	return &service{}
}

func (s *service) HandleNotification(ctx context.Context, body io.Reader) error {
	log := logging.GetFromContext(ctx)

	n := Notification{}
	decoder := json.NewDecoder(body)
	err := decoder.Decode(&n)
	if err != nil {
		return err
	}

	for _, e := range n.Entities {
		entity := Entity{}
		err := json.Unmarshal(e, &entity)
		if err != nil {
			return err
		}

		switch strings.ToLower(entity.Type) {
		case "indoorenvironmentobserved":
			err := s.handleIndoorEnvironmentObserved(ctx, e)
			if err != nil {
				return err
			}
		default:
			log.Debug("unsupported smart model", "type", entity.Type)
			continue
		}
	}

	return nil
}

func (s *service) handleIndoorEnvironmentObserved(ctx context.Context, data json.RawMessage) error {
	// log := logging.GetFromContext(ctx)

	ieo := IndoorEnvironmentObserved{}
	err := json.Unmarshal(data, &ieo)
	if err != nil {
		return err
	}

	do := ieo.GetDateObserved()
	_ = do

	p := ieo.GetFloat64Properties()
	_ = p
	//TODO: spara data i databasen

	return nil
}

func (s *service) QueryEntities(ctx context.Context, q map[string][]string) ([]Entity, error) {

	//TODO: kolla i q efter filter och hämta data från databasen

	return []Entity{}, nil
}

type Entity struct {
	Id   string `json:"id"`
	Type string `json:"type"`
}

type Notification struct {
	Entity
	SubscriptionId string            `json:"subscriptionId"`
	NotifiedAt     string            `json:"notifiedAt"`
	Entities       []json.RawMessage `json:"data"`
}

type GeoJSON struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates,omitempty"`
	// For GeometryCollection
	Geometries []GeoJSON `json:"geometries,omitempty"`
}

type DateTimeProperty struct {
	Type  string `json:"@type"`
	Value string `json:"@value"`
}

// NGSIProperty represents an NGSI-LD property with type and value.
type NGSIProperty[T float64 | any] struct {
	Type       string    `json:"type"`
	Value      T         `json:"value"`
	UnitCode   string    `json:"unitCode,omitempty"`
	ObservedAt time.Time `json:"observedAt,omitempty"`
}

// NGSIGeoProperty represents an NGSI-LD geo property.
type NGSIGeoProperty struct {
	Type  string  `json:"type"`
	Value GeoJSON `json:"value"`
}

// NGSIRelationship represents an NGSI-LD relationship.
type NGSIRelationship struct {
	Type   string `json:"type"`
	Object string `json:"object"`
}

// IndoorEnvironmentObservedNormalized represents the NGSI-LD normalized format.
type IndoorEnvironmentObserved struct {
	Context any `json:"@context,omitempty"`
	Entity
	DateObserved        *NGSIProperty[DateTimeProperty] `json:"dateObserved,omitempty"`
	Location            *NGSIGeoProperty                `json:"location,omitempty"`
	Address             *NGSIProperty[string]           `json:"address,omitempty"`
	Temperature         *NGSIProperty[float64]          `json:"temperature,omitempty"`
	RelativeHumidity    *NGSIProperty[float64]          `json:"relativeHumidity,omitempty"`
	AtmosphericPressure *NGSIProperty[float64]          `json:"atmosphericPressure,omitempty"`
	Illuminance         *NGSIProperty[float64]          `json:"illuminance,omitempty"`
	CO2                 *NGSIProperty[float64]          `json:"co2,omitempty"`
	PeopleCount         *NGSIProperty[float64]          `json:"peopleCount,omitempty"`
	SensorPlacement     *NGSIProperty[string]           `json:"sensorPlacement,omitempty"`
	SensorHeight        *NGSIProperty[float64]          `json:"sensorHeight,omitempty"`
	RefDevice           *NGSIRelationship               `json:"refDevice,omitempty"`
	RefPointOfInterest  *NGSIRelationship               `json:"refPointOfInterest,omitempty"`
}

func (i *IndoorEnvironmentObserved) GetDateObserved() time.Time {
	if i.DateObserved == nil {
		return time.Time{}
	}

	do, err := time.Parse(time.RFC3339, i.DateObserved.Value.Value)

	if err != nil {
		return time.Time{}
	}

	return do
}

func (i *IndoorEnvironmentObserved) GetFloat64Properties() map[string]NGSIProperty[float64] {
	props := make(map[string]NGSIProperty[float64])

	if i.Temperature != nil {
		props["temperature"] = *i.Temperature
	}
	if i.RelativeHumidity != nil {
		props["relativeHumidity"] = *i.RelativeHumidity
	}
	if i.AtmosphericPressure != nil {
		props["atmosphericPressure"] = *i.AtmosphericPressure
	}
	if i.Illuminance != nil {
		props["illuminance"] = *i.Illuminance
	}
	if i.CO2 != nil {
		props["co2"] = *i.CO2
	}
	if i.PeopleCount != nil {
		props["peopleCount"] = *i.PeopleCount
	}
	if i.SensorHeight != nil {
		props["sensorHeight"] = *i.SensorHeight
	}

	return props
}
