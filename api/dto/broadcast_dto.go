package dto

// CameraResponse is a camera that visitors can watch. It does not say who uses it.
type CameraResponse struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

// OpenCameraRequest has the WebRTC offer of the phone, and which of its tracks are which.
type OpenCameraRequest struct {
	Name       string `json:"name" binding:"required,max=120"`
	Offer      string `json:"offer" binding:"required,max=20000"`
	VideoTrack string `json:"video_track" binding:"required,max=16"`
	AudioTrack string `json:"audio_track" binding:"max=16"` // Empty without sound
}

type OpenCameraResponse struct {
	ID     uint64 `json:"id"`
	Answer string `json:"answer"`
}

// ViewerResponse has the WebRTC offer that the browser must answer.
type ViewerResponse struct {
	ID    string `json:"id"`
	Offer string `json:"offer"`
}

type AnswerRequest struct {
	Answer string `json:"answer" binding:"required,max=20000"`
}
