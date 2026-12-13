interface Aviso {
  titulo: string;
  descricao: string;
  erro?: boolean;
}

const ID = "aviso-do-login";

// O aviso vive no body: a tela de entrar desmonta ao navegar, e a mensagem tem de continuar visível.
export function mostrarAviso(aviso: Aviso): void {
  document.getElementById(ID)?.remove();
  const caixa = document.createElement("div");
  caixa.id = ID;
  caixa.className =
    "pointer-events-none fixed top-0 right-0 left-0 z-[100] flex flex-col p-4 sm:top-auto sm:bottom-0 sm:left-auto sm:w-full sm:max-w-[420px]";
  caixa.append(cartao(aviso));
  document.body.append(caixa);
  // erro fica até fechar; sucesso some sozinho
  if (!aviso.erro) setTimeout(() => caixa.remove(), 5000);
}

function cartao(aviso: Aviso): HTMLDivElement {
  const no = document.createElement("div");
  const cor = cores(aviso.erro === true);
  no.setAttribute("role", aviso.erro ? "alert" : "status");
  no.className = "pointer-events-auto relative rounded-xl border p-6 pr-8 shadow-lg";
  no.style.background = cor.fundo;
  no.style.color = cor.tinta;
  no.style.borderColor = cor.borda;
  no.append(texto("text-sm font-semibold", aviso.titulo));
  no.append(texto("mt-1 text-sm opacity-90", aviso.descricao));
  no.append(fechar());
  return no;
}

function texto(classe: string, conteudo: string): HTMLParagraphElement {
  const no = document.createElement("p");
  no.className = classe;
  no.textContent = conteudo;
  return no;
}

function fechar(): HTMLButtonElement {
  const botao = document.createElement("button");
  botao.type = "button";
  botao.className =
    "absolute top-2 right-2 rounded-lg p-1 opacity-0 hover:opacity-100 focus:opacity-100";
  botao.setAttribute("aria-label", "Fechar");
  botao.append(iconeFechar());
  botao.addEventListener("click", () => document.getElementById(ID)?.remove());
  return botao;
}

function iconeFechar(): SVGSVGElement {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("class", "h-4 w-4");
  svg.setAttribute("aria-hidden", "true");
  const caminho = document.createElementNS("http://www.w3.org/2000/svg", "path");
  caminho.setAttribute("d", "M18 6 6 18M6 6l12 12");
  caminho.setAttribute("fill", "none");
  caminho.setAttribute("stroke", "currentColor");
  caminho.setAttribute("stroke-width", "2");
  caminho.setAttribute("stroke-linecap", "round");
  svg.append(caminho);
  return svg;
}

function cores(erro: boolean): { fundo: string; tinta: string; borda: string } {
  const escuro = document.documentElement.dataset.tema === "escuro";
  if (erro && escuro)
    return { fundo: "hsl(0 82% 63%)", tinta: "hsl(222 45% 8%)", borda: "hsl(0 82% 63%)" };
  if (erro) return { fundo: "hsl(0 72% 51%)", tinta: "#fff", borda: "hsl(0 72% 51%)" };
  if (escuro)
    return { fundo: "hsl(216 70% 6%)", tinta: "hsl(208 60% 94%)", borda: "hsl(213 40% 20%)" };
  return { fundo: "hsl(220 40% 97%)", tinta: "hsl(219 41% 16%)", borda: "hsl(216 24% 88%)" };
}
