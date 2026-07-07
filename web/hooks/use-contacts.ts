import { useQuery } from "@tanstack/react-query";

import { listContacts, type ListContactsParams } from "@/services/contacts";

export function useContacts(params: ListContactsParams) {
  return useQuery({
    queryKey: ["contacts", params],
    queryFn: () => listContacts(params),
    placeholderData: (previous) => previous,
  });
}
