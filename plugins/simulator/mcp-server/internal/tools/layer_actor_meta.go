package tools

// getLayerActorMeta reads metadata for an actor placed on a graph layer.
// Backend endpoint: GET /papi/1.0/graph_layers/actors/{layerId}
const getLayerActorMetaPath = "/papi/1.0/graph_layers/actors/{layerId}"

func buildGetLayerActorMetaURL(id string) string {
	return "/papi/1.0/graph_layers/actors/" + id
}
