# API Changes - Song Metadata Editing

## Endpoint: Update Song

### Route
```
PUT /api/v1/songs/{id}
```

### Request Body
```json
{
  "genre": "Folk",           // Optional: Z:genre field from ABC
  "copyright": "© 2024",     // Optional: Z:copyright field from ABC
  "tocinfo": "Composer: Name" // Optional: C:M: style info from ABC
}
```

### Response (200 OK)
```json
{
  "id": 123,
  "title": "Amazing Grace",
  "filename": "amazing_grace.abc",
  "genre": "Folk",
  "copyright": "© 2024",
  "tocinfo": "Composer: Name",
  "projects": [
    {
      "id": 1,
      "title": "Christmas 2024",
      "short_name": "xmas24"
    }
  ]
}
```

### Error Responses
- **400 Bad Request**: Invalid request body
- **404 Not Found**: Song with given ID doesn't exist
- **500 Internal Server Error**: Database error

### Implementation Notes

#### Type Definition (Go)
```go
type UpdateSongRequest struct {
    Genre     *string `json:"genre" example:"Hymn"`
    Copyright *string `json:"copyright" example:"©2024 Composer"`
    Tocinfo   *string `json:"tocinfo" example:"Composer: Name"`
}
```

#### Type Definition (TypeScript)
```typescript
interface UpdateSongRequest {
  genre?: string | null
  copyright?: string | null
  tocinfo?: string | null
}
```

#### Service Method
```go
func (s *songService) UpdateMetadata(
  ctx context.Context, 
  id int, 
  updates map[string]interface{}
) (*Song, error)
```

**Key Behavior**:
- Only provided fields are updated
- Null/undefined values are ignored
- Empty strings clear the field
- One song update per request

---

## Related Endpoints

### Get Song
```
GET /api/v1/songs/{id}
```
Returns complete SongResponse with all metadata fields.

### List Songs
```
GET /api/v1/songs
GET /api/v1/songs?page=1&limit=100
```
Returns SongListResponse with metadata in each song.

### Search Songs
```
GET /api/v1/songs/search?q=query&title=true&filename=false&genre=false
```
Supports searching in genre field with `genre=true` parameter.

---

## ABC File Import Behavior

### Smart Field Detection
When importing ABC files, the system intelligently handles metadata:

```go
type ABCMetadata struct {
    Title          string
    Genre          string
    Copyright      string
    Tocinfo        string
    HasGenre       bool  // Tracks if field was in file
    HasCopyright   bool
    HasTocinfo     bool
}
```

### Update Strategy
- **New Songs**: All fields are set from ABC file
- **Existing Songs**: Only fields present in ABC file override DB values
- **Missing Fields**: Existing DB values are preserved
- **Change Detection**: Reports which fields actually changed

### Example Scenarios

#### Scenario 1: Re-import with partial metadata
```
ABC File: Z:genre, Z:copyright (NO Tocinfo)
Result: Genre & Copyright updated, Tocinfo preserved from DB
```

#### Scenario 2: Re-import without metadata
```
ABC File: Only T: (title), no Z:* fields
Result: Title updated, Genre/Copyright/Tocinfo all preserved from DB
```

#### Scenario 3: New import
```
ABC File: T:, Z:genre, Z:copyright, C:M:
Result: All fields set from file
```

---

## Frontend Implementation

### API Service
```typescript
songApi.update(id: number, data: {
  genre?: string,
  copyright?: string,
  tocinfo?: string
}): Promise<SongResponse>
```

### Usage Example (Vue Component)
```typescript
const updateGenreMutation = useMutation({
  mutationFn: ({ id, genre }: { id: number; genre: string }) =>
    songApi.update(id, { genre }),
  onSuccess: () => queryClient.invalidateQueries({ queryKey: ['songs'] })
})

updateGenreMutation({ id: 123, genre: 'Folk' })
```

### Edit Locations
1. **EditProjectSongModal.vue** - Edit within project context
2. **SongsView.vue** - Inline genre edit in song table
3. **SongDetailView.vue** - Can add edit modal (future enhancement)

---

## Backward Compatibility
✅ All changes are backward compatible:
- All new fields are optional
- Existing requests without metadata fields continue to work
- Database structure unchanged (fields already existed)
- Clients don't need to send metadata fields

## Version Info
- **API Version**: v1 (no breaking changes)
- **Introduced**: v0.2.0
- **Build Date**: 2026-02-19 17:28:33
