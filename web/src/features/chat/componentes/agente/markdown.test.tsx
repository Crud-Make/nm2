import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterContextProvider,
} from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";

import { Markdown } from "./markdown";

afterEach(() => cleanup());

test("renderiza negrito, lista e link sem HTML cru", () => {
  const { container } = render(
    <Markdown
      texto={
        "# Título\n**Privacidade:** ok\n- um\n- dois\n1. a\n[site](https://x.com) <b>x</b>"
      }
    />,
  );
  expect(screen.getByText("Privacidade:").tagName).toBe("STRONG");
  expect(container.querySelectorAll("ul li")).toHaveLength(2);
  expect(container.querySelectorAll("ol li")).toHaveLength(1);
  expect(screen.getByRole("link", { name: "site" }).getAttribute("href")).toBe(
    "https://x.com",
  );
  expect(container.querySelector("b")).toBeNull();
});

test.each([
  "/tarefas?aberto=0193a5c0-0000-7000-8000-000000000001",
  "/caixa?aba=todas&conversa=0193a5c0-0000-7000-8000-000000000002",
  "/processos/0193a5c0-0000-7000-8000-000000000003",
])("o caminho do sistema abre na mesma aba, sem recarregar: %s", async (caminho) => {
  const history = createMemoryHistory({ initialEntries: ["/chat"] });
  const router = createRouter({ routeTree: createRootRoute(), history });
  render(
    <RouterContextProvider router={router}>
      <Markdown texto={`Veja [a prova](${caminho}).`} />
    </RouterContextProvider>,
  );
  const link = screen.getByRole("link", { name: "a prova" });
  expect(link.getAttribute("href")).toBe(caminho);
  expect(link.getAttribute("target")).toBeNull();
  // false: o clique não segue para o navegador, que recarregaria a página
  expect(fireEvent.click(link)).toBe(false);
  await waitFor(() => expect(history.location.href).toBe(caminho));
});

test("espaço em volta do endereço não quebra o link", () => {
  render(<Markdown texto="[site]( https://x.com )" />);
  expect(screen.getByRole("link", { name: "site" }).getAttribute("href")).toBe(
    "https://x.com",
  );
});

test.each(["//site", " //site", "/\\site", "javascript:alert(1)", "data:text/html,x", "tarefas?aberto=1"])(
  "outro endereço continua texto: %s",
  (endereco) => {
    const { container } = render(<Markdown texto={`[x](${endereco})`} />);
    expect(container.querySelector("a")).toBeNull();
    expect(container.textContent).toBe(`[x](${endereco})`);
  },
);
