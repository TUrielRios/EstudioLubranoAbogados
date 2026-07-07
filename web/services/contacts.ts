import { apiFetch } from "@/lib/api-client";
import type {
  Contact,
  ImportConfirmResponse,
  ImportPreviewResponse,
  ListContactsResponse,
} from "@/types/contact";

export interface ListContactsParams {
  estado?: string;
  search?: string;
  page?: number;
  page_size?: number;
}

export function listContacts(params: ListContactsParams = {}) {
  const query = new URLSearchParams();
  if (params.estado) query.set("estado", params.estado);
  if (params.search) query.set("search", params.search);
  if (params.page) query.set("page", String(params.page));
  if (params.page_size) query.set("page_size", String(params.page_size));
  const qs = query.toString();
  return apiFetch<ListContactsResponse>(`/contacts${qs ? `?${qs}` : ""}`);
}

export function getContact(id: string) {
  return apiFetch<Contact>(`/contacts/${id}`);
}

export function previewImport(file: File) {
  const formData = new FormData();
  formData.append("file", file);
  return apiFetch<ImportPreviewResponse>("/contacts/import/preview", {
    method: "POST",
    body: formData,
  });
}

export function confirmImport(importSessionId: string) {
  return apiFetch<ImportConfirmResponse>("/contacts/import/confirm", {
    method: "POST",
    body: { import_session_id: importSessionId },
  });
}
