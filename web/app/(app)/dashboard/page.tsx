"use client";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { SummaryCards } from "@/components/dashboard/summary-cards";
import { useDashboardSummary } from "@/hooks/use-dashboard-summary";

export default function DashboardPage() {
  const { data, isLoading } = useDashboardSummary();

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Dashboard</h1>
        <p className="text-sm text-muted-foreground">
          Actividad del estudio en tiempo real
        </p>
      </div>

      <SummaryCards summary={data} isLoading={isLoading} />

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Operadores hoy</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {data?.por_operador.length ? (
              data.por_operador.map((op) => (
                <div
                  key={op.operador_id}
                  className="flex items-center justify-between text-sm"
                >
                  <span>{op.nombre}</span>
                  <span className="font-medium tabular-nums">
                    {op.llamadas_hoy} llamadas
                  </span>
                </div>
              ))
            ) : (
              <p className="text-sm text-muted-foreground">
                No hay operadores activos.
              </p>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Actividad reciente</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {data?.actividad_reciente.length ? (
              data.actividad_reciente.map((item, i) => (
                <div key={i} className="text-sm">
                  <span className="font-medium">{item.action}</span>{" "}
                  <span className="text-muted-foreground">
                    · {item.entity_type} ·{" "}
                    {new Date(item.created_at).toLocaleString("es-AR")}
                  </span>
                </div>
              ))
            ) : (
              <p className="text-sm text-muted-foreground">
                Sin actividad reciente.
              </p>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
