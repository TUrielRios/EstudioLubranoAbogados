package calls

type NextContactResponse struct {
	CallID  string `json:"call_id"`
	Contact struct {
		ID            string `json:"id"`
		Nombre        string `json:"nombre"`
		Telefono      string `json:"telefono"`
		Direccion     string `json:"direccion,omitempty"`
		DNI           string `json:"dni,omitempty"`
		Cliente       string `json:"cliente,omitempty"`
		Observaciones string `json:"observaciones,omitempty"`
	} `json:"contact"`
}

type FinishCallRequest struct {
	Resultado     string `json:"resultado" binding:"required"`
	Observaciones string `json:"observaciones"`
	DuracionSeg   int32  `json:"duracion_seg"`
}
