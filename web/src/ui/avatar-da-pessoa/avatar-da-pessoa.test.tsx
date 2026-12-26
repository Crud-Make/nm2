import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { AvatarDaPessoa } from "./avatar-da-pessoa";
import { AVATARES } from "./catalogo";

function forma() {
  return screen.getByRole("img", { name: "Ana Souza" }).getAttribute("data-forma");
}

describe("AvatarDaPessoa", () => {
  it("foto vem antes do avatar", () => {
    const { container } = render(
      <AvatarDaPessoa nome="Ana Souza" fotoUrl="/v1/eu/foto?v=1" avatar="avatar-03" tamanho={32} />,
    );
    expect(forma()).toBe("foto");
    expect(container.querySelector("img")?.getAttribute("src")).toBe("/v1/eu/foto?v=1");
    expect(container.querySelector("[data-avatar]")).toBeNull();
  });

  it("sem foto mostra o avatar escolhido", () => {
    const { container } = render(
      <AvatarDaPessoa nome="Ana Souza" avatar="avatar-03" tamanho={32} />,
    );
    expect(forma()).toBe("avatar");
    expect(container.querySelector("[data-avatar]")?.getAttribute("data-avatar")).toBe("avatar-03");
  });

  it("sem foto nem avatar mostra as iniciais", () => {
    render(<AvatarDaPessoa nome="Ana Souza" tamanho={32} />);
    expect(forma()).toBe("iniciais");
    expect(screen.getByText("AS")).toBeTruthy();
  });

  it("foto que não carrega cai para o avatar", () => {
    const { container } = render(
      <AvatarDaPessoa nome="Ana Souza" fotoUrl="/quebrada" avatar="avatar-07" tamanho={32} />,
    );
    const img = container.querySelector("img");
    if (img === null) throw new Error("sem img");
    fireEvent.error(img);
    expect(forma()).toBe("avatar");
  });

  it("decorativo não repete o nome para o leitor de tela", () => {
    const { container } = render(<AvatarDaPessoa nome="Ana Souza" tamanho={24} decorativo />);
    expect(screen.queryByRole("img")).toBeNull();
    expect(container.firstElementChild?.getAttribute("aria-hidden")).toBe("true");
  });

  it("o conjunto tem os 12 avatares do contrato, cada um com descrição", () => {
    expect(AVATARES.map((a) => a.id)).toEqual(
      Array.from({ length: 12 }, (_, i) => `avatar-${String(i + 1).padStart(2, "0")}`),
    );
    expect(AVATARES.every((a) => a.descricao.length > 0)).toBe(true);
  });
});
