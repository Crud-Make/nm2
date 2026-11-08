import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { FormularioPublico } from "../api/formulario";
import { PaginaDoFormulario } from "./pagina-do-formulario";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});
afterAll(() => servidor.close());

const URL = "*/v1/publico/formulario/:token";
// exemplos com cara de exemplo, só para os testes
const PESSOA = "a0000000-0000-4000-8000-000000000001";

const duasPaginas: FormularioPublico = {
  nome: "Formulário exemplo",
  textoBotao: "Enviar",
  perguntas: [
    { id: "nome", tipo: "texto_curto", titulo: "Seu nome", obrigatoria: true, pagina: 0 },
    { id: "doc", tipo: "arquivo", titulo: "Documento", obrigatoria: true, pagina: 1 },
    {
      id: "quem",
      tipo: "pessoas",
      titulo: "Quem atende",
      obrigatoria: false,
      pagina: 1,
      pessoasElegiveis: [{ id: PESSOA, nome: "Pessoa Exemplo" }],
    },
  ],
};

const recebido = () =>
  HttpResponse.json({ mensagemFinal: "Recebido.", permitirReenviar: false }, { status: 201 });

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDoFormulario token="tk" />
    </QueryClientProvider>,
  );
}

async function irParaSegunda() {
  fireEvent.change(await screen.findByLabelText(/Seu nome/), { target: { value: "Ana" } });
  fireEvent.click(screen.getByRole("button", { name: "Continuar" }));
  expect(await screen.findByText("Página 2 de 2")).toBeTruthy();
}

describe("PaginaDoFormulario F2: páginas e arquivo", () => {
  it("pagina com Continuar e Voltar e envia o arquivo em multipart", async () => {
    // corpo multipart cru: o formData() do undici não lê o File do jsdom (como no chat)
    const envios: string[] = [];
    servidor.use(
      http.get(URL, () => HttpResponse.json(duasPaginas)),
      http.post(URL, async ({ request }) => {
        envios.push(await request.text());
        return recebido();
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Continuar" }));
    expect(await screen.findByText("Responda esta pergunta.")).toBeTruthy();
    await irParaSegunda();
    fireEvent.click(screen.getByRole("button", { name: "Voltar" }));
    expect(screen.getByText("Página 1 de 2")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Continuar" }));
    const pdf = new File(["%PDF"], "contrato.pdf", { type: "application/pdf" });
    fireEvent.change(screen.getByLabelText(/Documento/), { target: { files: [pdf] } });
    fireEvent.click(screen.getByRole("radio", { name: "Pessoa Exemplo" }));
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText("Recebido.")).toBeTruthy();
    const [envio = ""] = envios;
    const respostas = JSON.stringify({
      respostas: [
        { perguntaId: "nome", valor: "Ana" },
        { perguntaId: "doc", arquivoIndice: 0 },
        { perguntaId: "quem", valor: [PESSOA] },
      ],
    });
    expect(envio).toContain(`name="respostas"\r\n\r\n${respostas}`);
    // o nome do arquivo some no jsdom (o undici não reconhece o File dele); o tipo chega
    expect(envio).toMatch(/name="arquivos"; filename="[^"]+"\r\nContent-Type: application\/pdf/);
  });

  it("o 422 de uma pergunta da página anterior volta para ela", async () => {
    const semArquivo = { ...duasPaginas, perguntas: duasPaginas.perguntas.slice(0, 1) };
    const comSegunda = {
      ...semArquivo,
      perguntas: [...semArquivo.perguntas, { ...duasPaginas.perguntas[2]!, obrigatoria: true }],
    };
    servidor.use(
      http.get(URL, () => HttpResponse.json(comSegunda)),
      http.post(URL, () =>
        HttpResponse.json({ status: 422, title: "Nome inválido", detail: "nome" }, { status: 422 }),
      ),
    );
    montar();
    await irParaSegunda();
    fireEvent.click(screen.getByRole("radio", { name: "Pessoa Exemplo" }));
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText("Nome inválido")).toBeTruthy();
    expect(screen.getByText("Página 1 de 2")).toBeTruthy();
  });
});

describe("PaginaDoFormulario F2: capa, tema, marca e captcha", () => {
  const simples: FormularioPublico = {
    nome: "Formulário exemplo",
    textoBotao: "Enviar",
    perguntas: [{ id: "nome", tipo: "texto_curto", titulo: "Seu nome", obrigatoria: false }],
  };

  it("mostra a capa e o tema; sem escondeMarca o rodapé aparece", async () => {
    servidor.use(
      http.get(URL, () =>
        HttpResponse.json({
          ...simples,
          capa: { titulo: "Capa exemplo", subtitulo: "Subtítulo exemplo", temImagem: true },
          tema: { corPrimaria: "#123456", corFundo: "#fafafa" },
        }),
      ),
    );
    montar();
    expect(await screen.findByText("Capa exemplo")).toBeTruthy();
    expect(document.querySelector("img")?.getAttribute("src")).toBe(
      "/v1/publico/formulario/tk/capa",
    );
    const botao = screen.getByRole("button", { name: "Enviar" });
    expect(botao.style.backgroundColor).toBe("rgb(18, 52, 86)");
    expect(screen.getByRole("main").style.backgroundColor).toBe("rgb(250, 250, 250)");
    expect(screen.getByText("Feito com NM")).toBeTruthy();
  });

  it("escondeMarca tira o rodapé", async () => {
    servidor.use(http.get(URL, () => HttpResponse.json({ ...simples, escondeMarca: true })));
    montar();
    expect(await screen.findByLabelText(/Seu nome/)).toBeTruthy();
    expect(screen.queryByText("Feito com NM")).toBeNull();
  });

  it("com captcha, carrega o Turnstile e manda o token", async () => {
    vi.stubEnv("VITE_TURNSTILE_SITE_KEY", "chave-exemplo");
    const renderizar = vi.fn((_: HTMLElement, o: { callback: (t: string) => void }) => {
      o.callback("token-exemplo");
      return "w1";
    });
    vi.stubGlobal("turnstile", { render: renderizar, remove: vi.fn() });
    const corpos: unknown[] = [];
    servidor.use(
      http.get(URL, () => HttpResponse.json({ ...simples, captchaLigado: true })),
      http.post(URL, async ({ request }) => {
        corpos.push(await request.json());
        return recebido();
      }),
    );
    montar();
    await screen.findByLabelText(/Seu nome/);
    const script = document.head.querySelector<HTMLScriptElement>('script[src*="turnstile"]');
    script?.dispatchEvent(new Event("load"));
    await waitFor(() => expect(renderizar).toHaveBeenCalled());
    expect(renderizar.mock.calls[0]?.[1]).toMatchObject({ sitekey: "chave-exemplo" });
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText("Recebido.")).toBeTruthy();
    expect(corpos).toEqual([{ respostas: [], turnstileToken: "token-exemplo" }]);
  });

  it("com captcha e sem a chave no build, avisa", async () => {
    vi.stubEnv("VITE_TURNSTILE_SITE_KEY", "");
    servidor.use(http.get(URL, () => HttpResponse.json({ ...simples, captchaLigado: true })));
    montar();
    expect(await screen.findByText(/verificação contra robôs não está disponível/)).toBeTruthy();
  });
});
