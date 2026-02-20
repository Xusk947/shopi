package tools

// OnEntityUpdated is called when a tool successfully updates an entity so the frontend can refetch (avoid auto-save overwriting AI changes).
type OnEntityUpdated func(entity, id string)
