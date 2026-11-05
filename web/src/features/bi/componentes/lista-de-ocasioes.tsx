import { type ReactNode, useState } from "react";

import { Button } from "@/ui/button";

import { mensagemSugerida } from "../pos-venda";
import { type Alvo, RegistrarContato } from "./registrar-contato";

interface Item extends Alvo {
  detalhe: string;
  selo: string;
}

function Copiar({ texto }: { texto: string }) {
  const [estado, setEstado] = useState<"" | "ok" | "falhou">("");
  const copiar = async () => {
    try {
      await navigator.clipboard.writeText(texto);
      setEstado("ok");
    } catch {
      setEstado("falhou");
    }
  };
  return (
    <>
      <Button
        variante="fantasma"
        className="ml-auto h-6 px-2 text-xs"
        onClick={() => void copiar()}
      >
        {estado === "ok" ? "Copiado" : "Copiar"}
      </Button>
      {estado === "falhou" && (
        <p role="alert" className="w-full text-xs text-destructive">
          O navegador não deixou copiar. Selecione o texto e copie com Ctrl+C.
        </p>
      )}
    </>
  );
}

function Detalhe({ item }: { item: Item }) {
  const [registrando, setRegistrando] = useState(false);
  const mensagem = mensagemSugerida(item.motivo, item.nome);
  return (
    <div className="space-y-3 px-3 pb-3">
      <div className="space-y-2 rounded-md border bg-card p-3">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs text-muted-foreground">Mensagem sugerida</span>
          <Copiar texto={mensagem} />
        </div>
        <p className="text-sm leading-relaxed">{mensagem}</p>
        <p className="text-xs text-muted-foreground">
          Um começo de conversa. Ajuste do seu jeito antes de mandar: o sistema não envia nada
          sozinho.
        </p>
      </div>
      {registrando ? (
        <RegistrarContato alvo={item} aoFechar={() => setRegistrando(false)} />
      ) : (
        <div className="flex flex-wrap gap-2">
          <a
            href={`/controladoria/${item.clienteId}`}
            className="inline-flex h-8 items-center rounded-md border border-input bg-card px-3 text-sm hover:bg-pairar"
          >
            Abrir a pasta
          </a>
          <Button className="h-8" onClick={() => setRegistrando(true)}>
            Registrar contato
          </Button>
        </div>
      )}
    </div>
  );
}

export function ItemPosVenda({ item }: { item: Item }) {
  const [aberto, setAberto] = useState(false);
  return (
    <div className="rounded-md bg-muted">
      <button
        type="button"
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
        className="flex w-full min-w-0 items-center gap-3 p-3 text-left"
      >
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-medium">{item.nome}</span>
          <span className="block truncate text-xs text-muted-foreground">{item.detalhe}</span>
        </span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{item.selo}</span>
      </button>
      {aberto && <Detalhe item={item} />}
    </div>
  );
}

export function Bloco(p: {
  titulo: string;
  explica: string;
  vazio: string;
  total: number | null;
  children?: ReactNode;
}) {
  const conteudo = p.total === null ? "Ainda não disponível." : p.total === 0 ? p.vazio : null;
  return (
    <section className="min-w-0 rounded-lg border bg-card p-4">
      <div className="mb-1 flex items-center gap-2">
        <h3 className="truncate text-sm font-medium">{p.titulo}</h3>
        {p.total !== null && (
          <span
            className={`ml-auto shrink-0 text-lg leading-none font-semibold tabular-nums ${p.total > 0 ? "text-foreground" : "text-muted-foreground"}`}
          >
            {p.total}
          </span>
        )}
      </div>
      <p className="mb-3 text-xs text-muted-foreground">{p.explica}</p>
      {conteudo === null ? (
        <div className="flex flex-col gap-2">{p.children}</div>
      ) : (
        <p className="text-xs text-muted-foreground">{conteudo}</p>
      )}
    </section>
  );
}
