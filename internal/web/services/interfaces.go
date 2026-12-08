package services

type EmailSender interface {
	SendContactForm(name, email, message string) error
}

// AccessRequestSender envía las solicitudes de acceso de pruebas a Eidos.
type AccessRequestSender interface {
	SendEidosAccess(r EidosAccess) error
}
