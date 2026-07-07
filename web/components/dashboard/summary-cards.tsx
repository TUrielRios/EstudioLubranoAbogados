import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import type { DashboardSummary } from "@/types/dashboard";

interface Props {
  summary?: DashboardSummary;
  isLoading: boolean;
}

const cards = [
  { key: "llamadas_hoy", label: "Llamadas hoy" },
  { key: "llamadas_exitosas_hoy", label: "Exitosas" },
  { key: "llamadas_no_contestadas_hoy", label: "No contestadas" },
  { key: "contactos_pendientes", label: "Contactos pendientes" },
  { key: "contactos_sin_asignar", label: "Sin asignar" },
  { key: "operadores_activos", label: "Operadores activos" },
] as const;

export function SummaryCards({ summary, isLoading }: Props) {
  return (
    <div className="grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-6">
      {cards.map(({ key, label }) => (
        <Card key={key}>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {label}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {isLoading ? (
              <Skeleton className="h-8 w-16" />
            ) : (
              <p className="text-2xl font-semibold tabular-nums">
                {summary?.[key] ?? 0}
              </p>
            )}
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
