import { Badge } from "@/components/ui/badge";
import type { ContactEstado } from "@/types/contact";

const labels: Record<ContactEstado, string> = {
  pendiente: "Pendiente",
  en_gestion: "En gestión",
  contactado: "Contactado",
  no_contactar: "No contactar",
  cliente: "Cliente",
};

const variants: Record<ContactEstado, "default" | "secondary" | "outline" | "destructive"> = {
  pendiente: "secondary",
  en_gestion: "default",
  contactado: "outline",
  no_contactar: "destructive",
  cliente: "default",
};

export function EstadoBadge({ estado }: { estado: ContactEstado }) {
  return <Badge variant={variants[estado]}>{labels[estado]}</Badge>;
}
