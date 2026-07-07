package contacts

type CreateContactRequest struct {
	Nombre        string `json:"nombre" binding:"required"`
	Direccion     string `json:"direccion"`
	Localidad     string `json:"localidad"`
	Telefono      string `json:"telefono" binding:"required"`
	DNI           string `json:"dni"`
	Cliente       string `json:"cliente"`
	Observaciones string `json:"observaciones"`
}

type UpdateContactRequest struct {
	Nombre        string `json:"nombre" binding:"required"`
	Direccion     string `json:"direccion"`
	Localidad     string `json:"localidad"`
	Telefono      string `json:"telefono" binding:"required"`
	DNI           string `json:"dni"`
	Cliente       string `json:"cliente"`
	Observaciones string `json:"observaciones"`
	Estado        string `json:"estado" binding:"required"`
}

type ListContactsQuery struct {
	Estado   string `form:"estado"`
	Search   string `form:"search"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
}

type ListContactsResponse struct {
	Items    []Contact `json:"items"`
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}
