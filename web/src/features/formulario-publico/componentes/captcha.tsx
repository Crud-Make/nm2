import { useEffect, useRef, useState } from "react";

// o pedaço da API do Turnstile que a página usa (script da Cloudflare, decisão 027)
interface Turnstile {
  render(
    caixa: HTMLElement,
    opcoes: {
      sitekey: string;
      callback: (token: string) => void;
      "expired-callback": () => void;
      "error-callback": () => void;
    },
  ): string;
  remove(id: string): void;
}

declare global {
  interface Window {
    turnstile?: Turnstile;
  }
}

const SCRIPT = "https://challenges.cloudflare.com/turnstile/v0/api.js";
let carregando: Promise<void> | undefined;

// o script entra uma vez só na página; falhou, a próxima tentativa carrega de novo
function carregar(): Promise<void> {
  carregando ??= new Promise((pronto, falha) => {
    const script = document.createElement("script");
    script.src = SCRIPT;
    script.onload = () => pronto();
    script.onerror = () => {
      carregando = undefined;
      falha(new Error("turnstile indisponível"));
    };
    document.head.append(script);
  });
  return carregando;
}

// o widget do Turnstile; o token resolvido (ou o vencido, undefined) sobe para o envio
export function Captcha({ aoResolver }: { aoResolver: (token: string | undefined) => void }) {
  const caixa = useRef<HTMLDivElement>(null);
  const [falhou, setFalhou] = useState(false);
  const chave = import.meta.env.VITE_TURNSTILE_SITE_KEY;
  useEffect(() => {
    if (chave === undefined || chave === "") return;
    let vivo = true;
    let id: string | undefined;
    carregar().then(
      () => {
        if (!vivo || caixa.current === null || window.turnstile === undefined) return;
        id = window.turnstile.render(caixa.current, {
          sitekey: chave,
          callback: aoResolver,
          "expired-callback": () => aoResolver(undefined),
          "error-callback": () => aoResolver(undefined),
        });
      },
      () => vivo && setFalhou(true),
    );
    return () => {
      vivo = false;
      if (id !== undefined) window.turnstile?.remove(id);
    };
  }, [chave, aoResolver]);
  if (chave === undefined || chave === "") {
    return (
      <Aviso texto="A verificação contra robôs não está disponível. Avise quem enviou o link." />
    );
  }
  if (falhou) {
    return (
      <Aviso texto="Não foi possível carregar a verificação contra robôs. Confira a conexão e recarregue a página." />
    );
  }
  return <div ref={caixa} aria-label="Verificação contra robôs" />;
}

function Aviso({ texto }: { texto: string }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      {texto}
    </p>
  );
}
