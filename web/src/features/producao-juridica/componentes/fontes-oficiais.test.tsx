import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { FontesOficiais } from "./fontes-oficiais";

describe("FontesOficiais", () => {
  it("mostra cada fonte como link que abre em aba nova", () => {
    render(
      <FontesOficiais
        fontes={[
          { url: "https://www.planalto.gov.br/cf.htm", titulo: "Constituição Federal", trecho: "" },
          { url: "https://www.stj.jus.br/sumula", titulo: "Súmula 7 do STJ" },
        ]}
      />,
    );
    const link = screen.getByRole("link", { name: "Constituição Federal" });
    expect(link.getAttribute("href")).toBe("https://www.planalto.gov.br/cf.htm");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toBe("noopener noreferrer");
    // sem trecho (spec 101), a dica é o endereço, não um balão vazio
    expect(link.title).toBe("https://www.planalto.gov.br/cf.htm");
    expect(screen.getAllByRole("link")).toHaveLength(2);
    expect(screen.getByText("Fontes oficiais consultadas")).toBeTruthy();
  });

  it("avisa quando a consulta aos sites oficiais não rodou", () => {
    render(<FontesOficiais fontes={[]} indisponivel />);
    expect(
      screen.getByText(
        "Não consegui consultar os sites oficiais agora; a resposta veio sem consulta.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("sem fontes e com consulta feita, não mostra nada", () => {
    const { container } = render(<FontesOficiais fontes={[]} />);
    expect(container.textContent).toBe("");
  });
});
