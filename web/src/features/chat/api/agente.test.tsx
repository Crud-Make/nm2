import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, it } from "vitest";

import { chaveProposta, useRelerPropostasAbertas } from "./agente";

// spec 063, item 3: o "confirma" falado decide no servidor; só o cartão ainda aberto é relido
it("relê a proposta aberta e deixa a já decidida em paz", () => {
  const qc = new QueryClient();
  qc.setQueryData(chaveProposta("a"), { id: "a", status: "aberta" });
  qc.setQueryData(chaveProposta("b"), { id: "b", status: "aceita" });
  const envolto = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
  );
  renderHook(() => useRelerPropostasAbertas(), { wrapper: envolto }).result.current();
  expect(qc.getQueryState(chaveProposta("a"))?.isInvalidated).toBe(true);
  expect(qc.getQueryState(chaveProposta("b"))?.isInvalidated).toBe(false);
});
