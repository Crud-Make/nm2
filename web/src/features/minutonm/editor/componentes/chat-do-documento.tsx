import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import type { MensagemConversa } from "../../api/conversa";
import { formatarDataHora } from "../../formatacao";
import type { Alteracao } from "../api/alteracoes";
import { AlteracaoProposta, DecidirTodas } from "./alteracao";
import {
  useDecisoes,
  useMandarNoDocumento,
  type ChatDaMinuta,
  type Decisoes,
} from "./use-chat-do-documento";
import type { Salvamento } from "./use-salvar";

// a IA da tela só propõe: cada mudança vira alteração marcada que o advogado aceita ou recusa
export function ChatDoDocumento(p: {
  minutaId: string;
  chat: ChatDaMinuta;
  salvamento: Salvamento;
}) {
  const { conversa, alteracoes } = p.chat;
  const decisoes = useDecisoes(p.minutaId, p.salvamento);
  if (conversa.isPending) {
    return (
      <Carregando rotulo="Lendo o chat do documento">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (conversa.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler o chat."
        aoTentar={() => void conversa.refetch()}
      />
    );
  }
  const atuais = new Map((alteracoes.data ?? []).map((a) => [a.id, a]));
  const pendentes = [...atuais.values()].filter(
    (a) => a.estado === "pendente",
  ).length;
  const podeAceitar = !p.salvamento.sujo;
  return (
    <div className="space-y-3">
      <DecidirTodas
        pendentes={pendentes}
        decisoes={decisoes}
        podeAceitar={podeAceitar}
      />
      <Mensagens
        mensagens={conversa.data.mensagens}
        atuais={atuais}
        decisoes={decisoes}
        podeAceitar={podeAceitar}
      />
      <CaixaDoChat
        minutaId={p.minutaId}
        respondendo={conversa.data.respondendo}
      />
    </div>
  );
}

function Mensagens(p: {
  mensagens: MensagemConversa[];
  atuais: Map<string, Alteracao>;
  decisoes: Decisoes;
  podeAceitar: boolean;
}) {
  if (p.mensagens.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Peça uma mudança no texto. Cada mudança aparece marcada e só vale com o
        seu aceite.
      </p>
    );
  }
  return (
    <ol aria-label="Mensagens do chat" className="space-y-3">
      {p.mensagens.map((m) => (
        <Mensagem
          key={m.id}
          mensagem={m}
          alteracoes={(m.alteracoes ?? []).map((a) => p.atuais.get(a.id) ?? a)}
          decisoes={p.decisoes}
          podeAceitar={p.podeAceitar}
        />
      ))}
    </ol>
  );
}

function Mensagem(p: {
  mensagem: MensagemConversa;
  alteracoes: Alteracao[];
  decisoes: Decisoes;
  podeAceitar: boolean;
}) {
  const { mensagem } = p;
  const doAdvogado = mensagem.papel === "usuario";
  return (
    <li
      className={cn(
        "space-y-1 rounded-[18px] px-3 py-2 text-sm",
        doAdvogado
          ? "ml-6 rounded-br-[6px] bg-muted"
          : "mr-2 rounded-bl-[6px] border border-border",
      )}
    >
      <Corpo mensagem={mensagem} />
      {p.alteracoes.length > 0 && (
        <ul className="space-y-2">
          {p.alteracoes.map((a) => (
            <AlteracaoProposta
              key={a.id}
              alteracao={a}
              decisoes={p.decisoes}
              podeAceitar={p.podeAceitar}
            />
          ))}
        </ul>
      )}
      <p className="text-xs text-muted-foreground tabular-nums">
        {formatarDataHora(mensagem.criadaEm)}
      </p>
    </li>
  );
}

function Corpo({ mensagem }: { mensagem: MensagemConversa }) {
  if (mensagem.estado === "respondendo") {
    return (
      <p role="status" className="text-muted-foreground">
        Escrevendo…
      </p>
    );
  }
  if (mensagem.estado === "falhou") {
    return (
      <p role="alert" className="text-destructive">
        Resposta não escrita
        {mensagem.motivoFalha === undefined ? "" : `: ${mensagem.motivoFalha}`}
      </p>
    );
  }
  return <p className="whitespace-pre-wrap">{mensagem.texto}</p>;
}

// uma resposta por vez: enquanto escreve, a caixa espera
function CaixaDoChat({
  minutaId,
  respondendo,
}: {
  minutaId: string;
  respondendo: boolean;
}) {
  const envio = useMandarNoDocumento(minutaId);
  const [texto, setTexto] = useState("");
  const pode = texto.trim() !== "" && !respondendo && !envio.mandando;
  return (
    <form
      className="space-y-2"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (pode) envio.mandar(texto.trim(), () => setTexto(""));
      }}
    >
      <label htmlFor="pedido-do-chat" className="sr-only">
        Pedido sobre a minuta
      </label>
      <textarea
        id="pedido-do-chat"
        maxLength={4000}
        rows={3}
        placeholder="Ex.: encurte o tópico 2; inclua o pedido de tutela"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      {envio.aviso !== null && (
        <p role="alert" className="text-xs text-destructive">
          {envio.aviso}
        </p>
      )}
      <div className="flex items-center justify-end gap-3">
        {respondendo && (
          <span className="text-xs text-muted-foreground">
            Espere a resposta para pedir outra
          </span>
        )}
        <Button type="submit" className="h-8" disabled={!pode}>
          {envio.mandando ? "Mandando…" : "Mandar pedido"}
        </Button>
      </div>
    </form>
  );
}
