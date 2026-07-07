export type CallResultado =
  | "exitosa"
  | "no_contestada"
  | "ocupado"
  | "numero_erroneo"
  | "reagendar"
  | "no_interesado";

export interface QueuedContact {
  id: string;
  nombre: string;
  telefono: string;
  direccion?: string;
  dni?: string;
  cliente?: string;
  observaciones?: string;
}

export interface NextContactResponse {
  call_id: string;
  contact: QueuedContact;
}
