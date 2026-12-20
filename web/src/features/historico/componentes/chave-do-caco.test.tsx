import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { ChaveDoCaco } from "./chave-do-caco";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

describe("ChaveDoCaco", () => {
  it("liga a consulta estruturada pelo PUT e mostra o estado novo", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/caco/consulta-estruturada", () => HttpResponse.json({ ligada: false })),
      http.put("*/v1/caco/consulta-estruturada", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ ligada: true });
      }),
    );
    render(
      <QueryClientProvider client={new QueryClient()}>
        <ChaveDoCaco />
      </QueryClientProvider>,
    );
    const chave = await screen.findByRole("switch", { name: "Consulta estruturada do Caco" });
    expect(chave.getAttribute("aria-checked")).toBe("false");
    expect(screen.getByText(/nunca apresenta estimativa como contagem exata/)).toBeTruthy();
    fireEvent.click(chave);
    await waitFor(() => expect(chave.getAttribute("aria-checked")).toBe("true"));
    expect(corpos).toEqual([{ ligada: true }]);
    expect(screen.getByText(/com o número exato e a assinatura/)).toBeTruthy();
  });
});
