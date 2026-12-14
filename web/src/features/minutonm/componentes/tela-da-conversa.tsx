import { cn } from "cn";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useConversa, type MensagemConversa } from "../api/conversa";
import type { Minuta } from "../api/minutas";
import { formatarDataHora } from "../formatacao";
import { CaixaDaConversa, useMandarMensagem } from "./caixa-da-conversa";
import { MarcaSigilosa } from "./marca-sigilosa";
import { GerarMinutaComOrigem } from "./modo-da-minuta";

// modo Chat (spec 056, item 6): a resposta é mensagem, não documento; por isso não há editor nem exportar
export function TelaDaConversa({ minuta }: { minuta: Minuta }) {
  return (
    <div className="mx-auto max-w-[760px] space-y-3 p-4">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h1 className="text-[15px] font-semibold">{minuta.titulo}</h1>
            {minuta.sigilosa === true && <MarcaSigilosa />}
          </div>
          <p className="text-xs text-muted-foreground tabular-nums">
            Conversa · aberta em {formatarDataHora(minuta.criadaEm)}
          </p>
        </div>
        <GerarMinutaComOrigem minuta={minuta} />
      </header>
      <p className="border-l-2 border-atencao bg-atencao-fundo px-3 py-1.5 text-sm text-atencao">
        Confira nomes de terceiros antes de usar. Trechos marcados com
        [CONFERIR] precisam de pesquisa.
      </p>
      <Conversa
        minutaId={minuta.id}
        descartada={minuta.estado === "descartada"}
      />
    </div>
  );
}

function Conversa({
  minutaId,
  descartada,
}: {
  minutaId: string;
  descartada: boolean;
}) {
  const consulta = useConversa(minutaId);
  const envio = useMandarMensagem(minutaId);
  if (consulta.isPending) return <LendoConversa />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler a conversa."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const { mensagens, respondendo } = consulta.data;
  const podeRepetir = !descartada && !respondendo && !envio.mandando;
  return (
    <>
      <Mensagens
        mensagens={mensagens}
        aoMandarDeNovo={
          podeRepetir ? (texto) => envio.mandar(texto) : undefined
        }
      />
      {descartada ? (
        <Descartada aviso={envio.aviso} />
      ) : (
        <CaixaDaConversa
          respondendo={respondendo}
          mandando={envio.mandando}
          aviso={envio.aviso}
          aoMandar={envio.mandar}
        />
      )}
    </>
  );
}

// descartada em outra aba: o aviso do 409 fica, a caixa some
function Descartada({ aviso }: { aviso: string | null }) {
  return (
    <div className="space-y-1 text-sm">
      {aviso !== null && (
        <p role="alert" className="text-destructive">
          {aviso}
        </p>
      )}
      <p className="text-muted-foreground">
        Conversa descartada; não recebe mensagem nova.
      </p>
    </div>
  );
}

function LendoConversa() {
  return (
    <Carregando rotulo="Lendo a conversa">
      <div className="space-y-3">
        <Esqueleto className="ml-auto h-12 w-2/3" />
        <Esqueleto className="h-24 w-3/4" />
      </div>
    </Carregando>
  );
}

function Mensagens(p: {
  mensagens: MensagemConversa[];
  aoMandarDeNovo: ((texto: string) => void) | undefined;
}) {
  const { mensagens, aoMandarDeNovo } = p;
  if (mensagens.length === 0)
    return <EstadoVazio titulo="Nenhuma mensagem nesta conversa" />;
  // só a última falha ganha "Mandar de novo"; as antigas ficam com o motivo
  const ultimaFalha = mensagens.findLastIndex((m) => m.estado === "falhou");
  return (
    <ol aria-label="Mensagens" className="space-y-3.5">
      {mensagens.map((m, i) => (
        <Mensagem
          key={m.id}
          mensagem={m}
          aoMandarDeNovo={
            aoMandarDeNovo === undefined || i !== ultimaFalha
              ? undefined
              : () => aoMandarDeNovo(perguntaAntes(mensagens, i))
          }
        />
      ))}
    </ol>
  );
}

// "mandar de novo" repete a mensagem do advogado que ficou sem resposta
function perguntaAntes(mensagens: MensagemConversa[], indice: number): string {
  const anterior = mensagens
    .slice(0, indice)
    .findLast((m) => m.papel === "usuario");
  return anterior?.texto ?? "";
}

function Mensagem(p: {
  mensagem: MensagemConversa;
  aoMandarDeNovo: (() => void) | undefined;
}) {
  const { mensagem } = p;
  const doAdvogado = mensagem.papel === "usuario";
  return (
    <li
      className={cn(
        "max-w-[min(68ch,75%)] space-y-1 rounded-[18px] px-3 py-2 text-sm",
        doAdvogado
          ? "ml-auto rounded-br-[6px] bg-muted"
          : "rounded-bl-[6px] border border-border",
      )}
    >
      <CorpoDaMensagem mensagem={mensagem} aoMandarDeNovo={p.aoMandarDeNovo} />
      <p className="text-xs text-muted-foreground tabular-nums">
        {formatarDataHora(mensagem.criadaEm)}
      </p>
    </li>
  );
}

function CorpoDaMensagem(p: {
  mensagem: MensagemConversa;
  aoMandarDeNovo: (() => void) | undefined;
}) {
  const { estado, texto, motivoFalha } = p.mensagem;
  if (estado === "respondendo") {
    return (
      <p role="status" className="text-muted-foreground">
        Escrevendo…
      </p>
    );
  }
  if (estado === "falhou") {
    return (
      <div role="alert" className="space-y-1">
        <p className="font-medium text-destructive">Resposta não escrita</p>
        {motivoFalha !== undefined && (
          <p className="text-destructive">{motivoFalha}</p>
        )}
        {p.aoMandarDeNovo !== undefined && (
          <Button
            variante="contorno"
            className="h-8"
            onClick={p.aoMandarDeNovo}
          >
            Mandar de novo
          </Button>
        )}
      </div>
    );
  }
  return <p className="whitespace-pre-wrap">{texto}</p>;
}
