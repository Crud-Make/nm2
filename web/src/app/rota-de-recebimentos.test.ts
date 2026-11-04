import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it } from "vitest";

import { ITENS_DO_MENU } from "./catalogo-do-menu";
import { criarRouter } from "./router";

describe("rota /recebimentos", () => {
  it("responde e não tem item no menu", () => {
    expect(ITENS_DO_MENU.some((item) => item.caminho === "/recebimentos")).toBe(false);
    expect(ITENS_DO_MENU.some((item) => item.rotulo === "Recebimentos")).toBe(false);
    const router = criarRouter(new QueryClient());
    const caminhos = Object.values(router.routesById).map((rota) => rota.fullPath);
    expect(caminhos).toContain("/recebimentos");
  });
});
