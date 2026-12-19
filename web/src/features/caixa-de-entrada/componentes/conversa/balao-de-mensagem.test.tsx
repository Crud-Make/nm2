import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { Mensagem } from "@/api/tipos";

import { BalaoDeMensagem } from "./balao-de-mensagem";

const base: Mensagem = {
  id: "m-1",
  direcao: "recebida",
  autor: "cliente",
  tipo: "texto",
  status: "recebida",
  enviadaEm: new Date().toISOString(),
};

function montar(
  extra: Partial<Mensagem>,
  aoTentarDeNovo?: (m: Mensagem) => void,
) {
  const mensagem = { ...base, ...extra };
  return render(
    <ol>
      <BalaoDeMensagem
        linha={{ mensagem, abreODia: false, inicioDoGrupo: true }}
        aoTentarDeNovo={aoTentarDeNovo}
      />
    </ol>,
  );
}

const enviada = {
  direcao: "enviada",
  autor: "humano",
  autorNome: "Ana Lima",
} as const;

describe("BalaoDeMensagem: mídia", () => {
  it("imagem abre grande, Esc fecha e o foco volta para a miniatura", () => {
    montar({
      tipo: "imagem",
      midia: {
        disponivel: true,
        mime: "image/jpeg",
        tamanho: 9,
        legenda: "RG",
      },
    });
    expect(screen.getByRole("img", { name: "RG" }).getAttribute("src")).toBe(
      "/v1/mensagens/m-1/midia",
    );
    const miniatura = screen.getByRole("button", {
      name: "Abrir imagem em tamanho grande",
    });
    fireEvent.click(miniatura);
    const visualizador = screen.getByRole("dialog", {
      name: "Imagem em tamanho grande",
    });
    expect(document.activeElement).toBe(
      screen.getByRole("button", { name: "Fechar imagem" }),
    );
    expect(visualizador).toBeTruthy();
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(miniatura);
  });

  it("documento com tipo, tamanho legível e baixar", () => {
    montar({
      tipo: "documento",
      midia: {
        disponivel: true,
        mime: "application/pdf",
        tamanho: 245_760,
        nomeArquivo: "contrato.pdf",
      },
    });
    expect(screen.getByText("PDF · 240 KB")).toBeTruthy();
    const baixar = screen.getByRole("link", { name: "Baixar contrato.pdf" });
    expect(baixar.getAttribute("href")).toBe(
      "/v1/mensagens/m-1/midia?baixar=true",
    );
  });

  it("nota de voz ouvida tem microfone azul e player acessível", () => {
    montar({
      ...enviada,
      tipo: "audio",
      status: "tocada",
      midia: { disponivel: true, mime: "audio/ogg", tamanho: 9, voz: true },
    });
    expect(
      screen.getByRole("img", { name: "Nota de voz ouvida" }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tocar áudio" })).toBeTruthy();
    expect(
      screen.getByRole("slider", { name: "Posição do áudio" }),
    ).toBeTruthy();
    expect(screen.getByText("0:00")).toBeTruthy();
  });

  it("sem o arquivo: baixando, e o vídeo antigo fica indisponível", () => {
    montar({
      tipo: "video",
      midia: { disponivel: false, mime: "video/mp4", tamanho: 9 },
    });
    expect(screen.getByRole("status").textContent).toBe("Vídeo: baixando…");
    const antiga = new Date(Date.now() - 8 * 24 * 60 * 60_000).toISOString();
    montar({
      id: "m-2",
      tipo: "video",
      enviadaEm: antiga,
      midia: { disponivel: false, mime: "video/mp4", tamanho: 9 },
    });
    expect(screen.getByText("Vídeo: mídia indisponível")).toBeTruthy();
  });

  it("imagem que não abre vira mídia indisponível", () => {
    montar({
      tipo: "imagem",
      midia: { disponivel: true, mime: "image/jpeg", tamanho: 9 },
    });
    fireEvent.error(screen.getByRole("img", { name: "Imagem" }));
    expect(screen.getByRole("status").textContent).toBe(
      "Imagem: mídia indisponível",
    );
  });
});

describe("BalaoDeMensagem: tiquinhos", () => {
  it.each([
    ["enviando", "Enviando"],
    ["enviada", "Enviada"],
    ["entregue", "Entregue"],
    ["lida", "Lida"],
  ] as const)("%s mostra %s", (status, rotulo) => {
    montar({ ...enviada, texto: "Oi", status });
    expect(screen.getByRole("img", { name: rotulo })).toBeTruthy();
  });

  it("otimista com mídia mostra enviando sem pedir o arquivo", () => {
    montar({
      ...enviada,
      tipo: "imagem",
      status: "enviando",
      midia: { disponivel: false, mime: "image/jpeg", tamanho: 9 },
    });
    expect(screen.getByRole("status").textContent).toBe("Imagem: enviando…");
    expect(document.querySelector("img")).toBeNull();
  });

  it("falhou mostra o motivo e tentar de novo só com quem reenvia", () => {
    const reenviar = vi.fn();
    montar(
      {
        ...enviada,
        texto: "Oi",
        status: "falhou",
        erro: "a Meta não respondeu",
      },
      reenviar,
    );
    expect(screen.getByRole("alert").textContent).toContain(
      "Não enviada: a Meta não respondeu",
    );
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(reenviar).toHaveBeenCalledWith(
      expect.objectContaining({ id: "m-1" }),
    );
  });

  it("falhou sem reenvio não mostra botão", () => {
    montar({ ...enviada, texto: "Oi", status: "falhou" });
    expect(screen.getByRole("alert").textContent).toBe("Não enviada");
    expect(screen.queryByRole("button", { name: "Tentar de novo" })).toBeNull();
  });
});
