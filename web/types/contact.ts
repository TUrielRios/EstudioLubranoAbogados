export type ContactEstado =
  | "pendiente"
  | "en_gestion"
  | "contactado"
  | "no_contactar"
  | "cliente";

export interface Contact {
  id: string;
  nombre: string;
  direccion?: string;
  localidad?: string;
  telefono: string;
  dni?: string;
  cliente?: string;
  observaciones?: string;
  estado: ContactEstado;
  fecha_carga: string;
  ultima_llamada?: string;
  ultima_gestion?: string;
  operador_asignado?: string;
}

export interface ListContactsResponse {
  items: Contact[];
  total: number;
  page: number;
  page_size: number;
}

export interface RowErrorDTO {
  row: number;
  message: string;
}

export interface ImportPreviewResponse {
  import_session_id: string;
  total_rows: number;
  valid_rows: number;
  invalid_rows: number;
  duplicate_rows: number;
  sample: Array<Record<string, unknown>>;
  errors: RowErrorDTO[];
}

export interface ImportConfirmResponse {
  imported: number;
  skipped: number;
  errors: number;
}
