import { cn } from "cn";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useConversasDaPasta,
  useMensagensDaConversa,
  type Mensagem,
} from "../api/abas-ligadas";
import type { Pasta } from "../api/pasta";
import { dataEHora } from "./formatos";

const AUTOR: Record<NonNullable<Mensagem["autor"]>, string> = {
  cliente: "Cliente",
  ia: "Agente",
  humano: "Equipe",
};

interface Props {
  pasta: Pasta;
  aoAbrirConversa: (conversaId: string) => void;
  aoIrParaDados: () => void;
}

// mensagens dos contatos ligados, pela API da 030 B (031-E, cenário 37); responder é na caixa de entrada
// (spec 067, item 18)
export function AbaWhatsApp({ pasta, aoAbrirConversa, aoIrParaDados }: Props) {
  const conversas = useConversasDaPasta(pasta.contatos);
  if (pasta.contatos.length === 0) {
    return (
      <div className="space-y-3">
        <EstadoVazio titulo="Nenhum contato ligado">
          Ligue o contato do WhatsApp em Dados Pessoais para ver a conversa
          aqui.
        </EstadoVazio>
        <div className="flex justify-center">
          <Button variante="contorno" onClick={aoIrParaDados}>
            Ir para Dados Pessoais
          </Button>
        </div>
      </div>
    );
  }
  if (conversas.carregando) {
    return (
      <Carregando rotulo="Carregando conversas">
        <Esqueleto className="h-40" />
      </Carregando>
    );
  }
  if (conversas.erro) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as conversas. Confira a conexão e tente de novo."
        aoTentar={conversas.tentar}
      />
    );
  }
  if (conversas.dados.length === 0) {
    return (
      <EstadoVazio titulo="Nenhuma conversa com os contatos desta pasta" />
    );
  }
  return (
    <div className="space-y-4">
      {conversas.dados.map((c) => (
        <section
          key={c.id}
          aria-label={`Conversa com ${c.contato}`}
          className="rounded-md border"
        >
          <div className="flex items-center justify-between gap-2 border-b px-4 py-2">
            <h3 className="text-xs font-medium">
              {c.contato} · {c.canal === "whatsapp" ? "WhatsApp" : "Instagram"}
            </h3>
            <Button
              variante="contorno"
              className="h-7 text-xs"
              onClick={() => aoAbrirConversa(c.id)}
            >
              Abrir conversa completa
            </Button>
          </div>
          <MensagensDaConversa conversaId={c.id} />
        </section>
      ))}
    </div>
  );
}

function MensagensDaConversa({ conversaId }: { conversaId: string }) {
  const mensagens = useMensagensDaConversa(conversaId);
  if (mensagens.isPending) {
    return (
      <Carregando rotulo="Carregando mensagens">
        <Esqueleto className="m-4 h-24" />
      </Carregando>
    );
  }
  if (mensagens.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as mensagens. Tente de novo."
        aoTentar={() => void mensagens.refetch()}
      />
    );
  }
  if (mensagens.data.length === 0) {
    return (
      <p className="px-4 py-3 text-sm text-muted-foreground">
        Nenhuma mensagem ainda
      </p>
    );
  }
  return (
    <ol className="max-h-96 space-y-2 overflow-y-auto p-4">
      {mensagens.data.map((m) => (
        <li
          key={m.id}
          className={cn(
            "max-w-[85%] rounded-md px-3 py-2 text-sm",
            m.direcao === "enviada" ? "ml-auto bg-muted" : "border",
          )}
        >
          <p className="break-words whitespace-pre-wrap">
            {m.texto ?? `[${m.tipo}]`}
          </p>
          <p className="mt-1 text-[11px] text-muted-foreground">
            {m.autor !== undefined && `${AUTOR[m.autor]} · `}
            {dataEHora(m.enviadaEm)}
          </p>
        </li>
      ))}
    </ol>
  );
}
