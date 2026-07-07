export interface OperadorSummary {
  operador_id: string;
  nombre: string;
  llamadas_hoy: number;
}

export interface ActivityItem {
  action: string;
  entity_type: string;
  created_at: string;
}

export interface DashboardSummary {
  llamadas_hoy: number;
  llamadas_exitosas_hoy: number;
  llamadas_no_contestadas_hoy: number;
  contactos_pendientes: number;
  contactos_sin_asignar: number;
  contactos_total: number;
  operadores_activos: number;
  por_operador: OperadorSummary[];
  actividad_reciente: ActivityItem[];
}
