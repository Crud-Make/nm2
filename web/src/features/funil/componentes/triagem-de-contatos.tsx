import { useState } from "react";

import { Button } from "@/ui/button";

import {
  POR_PAGINA,
  palpiteEmPalavras,
  textoDoResultado,
  textoDoErroDaTriagem,
  useClassificar,
  useFilaDeTriagem,
  type AvisoDaTriagem,
  type ContatoParaTriar,
  type Decisao,
} from "../api/triagem";
import { iniciais } from "../regras";
import { Icone } from "./icones";

interface Props {
  aoVerConversa: (conversaId: string) => void;
  aoAvisar: (aviso: AvisoDaTriagem) => void;
}

// fechada mostra só quantos esperam; aberta lista os contatos (spec 036, itens 14 a 16)
export function TriagemDeContatos({ aoVerConversa, aoAvisar }: Props) {
  const [aberta, setAberta] = useState(false);
  const [pagina, setPagina] = useState(1);
  const fila = useFilaDeTriagem(pagina);
  const decidir = useDecidir(aoAvisar);
  if (fila.isPending) {
    return (
      <p role="status" className="text-sm text-muted-foreground">
        Carregando a triagem...
      </p>
    );
  }
  if (fila.isError) return <FalhaDaFila aoTentar={() => void fila.refetch()} />;
  const { itens, total } = fila.data;
  // a fila encolheu (classificou o último da página): volta para a última página que existe
  const ultima = Math.max(1, Math.ceil(total / POR_PAGINA));
  if (!fila.isPlaceholderData && pagina > ultima) setPagina(ultima);
  return (
    <section aria-label="Triagem" className="flex flex-col gap-2 rounded-md border bg-card px-3 py-2">
      <Resumo total={total} aberta={aberta} aoAlternar={() => setAberta((v) => !v)} />
      {aberta && total === 0 && (
        <p className="text-sm text-muted-foreground">Ninguém esperando triagem.</p>
      )}
      {aberta && total > 0 && (
        <Lista itens={itens} decidir={decidir} aoVerConversa={aoVerConversa} />
      )}
      {aberta && total > POR_PAGINA && <Paginas pagina={pagina} total={total} aoIr={setPagina} />}
    </section>
  );
}

function useDecidir(aoAvisar: (aviso: AvisoDaTriagem) => void) {
  const classificar = useClassificar();
  const aplicar = (contato: ContatoParaTriar, decisao: Decisao) => {
    const nome = contato.nome !== "" ? contato.nome : contato.telefone;
    classificar.mutate(
      { contatoId: contato.contatoId, decisao },
      {
        onSuccess: (valeu) => aoAvisar(textoDoResultado(nome, decisao, valeu)),
        onError: (erro) => aoAvisar({ tipo: "erro", texto: textoDoErroDaTriagem(erro) }),
      },
    );
  };
  return { aplicar, ocupado: classificar.isPending };
}

function Lista(p: {
  itens: ContatoParaTriar[];
  decidir: ReturnType<typeof useDecidir>;
  aoVerConversa: (conversaId: string) => void;
}) {
  return (
    <ul className="flex flex-col gap-1">
      {p.itens.map((contato) => (
        <LinhaDoContato
          key={contato.contatoId}
          contato={contato}
          ocupado={p.decidir.ocupado}
          aoDecidir={(decisao) => p.decidir.aplicar(contato, decisao)}
          aoVerConversa={() => p.aoVerConversa(contato.conversaId)}
        />
      ))}
    </ul>
  );
}

function Resumo(p: { total: number; aberta: boolean; aoAlternar: () => void }) {
  return (
    <button
      type="button"
      aria-expanded={p.aberta}
      onClick={p.aoAlternar}
      className="flex min-w-0 items-center gap-3 text-left"
    >
      <span className="min-w-0 flex-1">
        <span className="block text-sm font-medium tabular-nums">
          {p.total} {p.total === 1 ? "contato esperando triagem" : "contatos esperando triagem"}
        </span>
        <span className="block text-xs text-muted-foreground">
          Gente que escreveu no WhatsApp e ainda não entrou no funil. Diga quem é lead.
        </span>
      </span>
      <span className="shrink-0 text-xs text-muted-foreground">
        {p.aberta ? "Fechar" : "Abrir"}
      </span>
    </button>
  );
}

function LinhaDoContato(p: {
  contato: ContatoParaTriar;
  ocupado: boolean;
  aoDecidir: (decisao: Decisao) => void;
  aoVerConversa: () => void;
}) {
  const c = p.contato;
  const nome = c.nome !== "" ? c.nome : c.telefone;
  const palpite = palpiteEmPalavras(c.palpite);
  return (
    <li className="flex min-w-0 flex-wrap items-center gap-3 rounded-md bg-muted/50 px-3 py-1.5">
      <span className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-canal-acento-suave text-xs font-medium text-canal-acento">
        {iniciais(nome)}
      </span>
      <div className="min-w-0 flex-1">
        <p className="flex min-w-0 items-center gap-2">
          <span className="truncate text-sm font-medium">{nome}</span>
          <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums">
            {c.mensagens} {c.mensagens === 1 ? "mensagem" : "mensagens"} · {quando(c.ultimaEm)}
          </span>
        </p>
        <p className="mt-0.5 truncate text-xs text-muted-foreground">
          {c.texto !== "" ? c.texto : "Sem texto — só arquivo ou áudio"}
        </p>
        {palpite !== undefined && (
          <span
            className="mt-1 inline-block rounded-full border px-2 py-0.5 text-[10px] text-muted-foreground" // unslop-ignore: selo do palpite em pílula, igual ao NM ONE
          >
            {palpite}
          </span>
        )}
      </div>
      <Decisoes nome={nome} ocupado={p.ocupado} aoDecidir={p.aoDecidir} aoVer={p.aoVerConversa} />
    </li>
  );
}

function Decisoes(p: {
  nome: string;
  ocupado: boolean;
  aoDecidir: (decisao: Decisao) => void;
  aoVer: () => void;
}) {
  return (
    <div className="flex shrink-0 items-center gap-1.5">
      <button
        type="button"
        aria-label={`Ver conversa de ${p.nome}`}
        title="Ver a conversa"
        onClick={p.aoVer}
        className="grid h-8 w-8 place-items-center rounded-lg text-muted-foreground hover:text-canal-acento"
      >
        <Icone nome="conversa" />
      </button>
      <Button
        variante="contorno"
        disabled={p.ocupado}
        onClick={() => p.aoDecidir("nao_lead")}
        className="h-8 px-3 text-xs"
      >
        Não é lead
      </Button>
      <Button disabled={p.ocupado} onClick={() => p.aoDecidir("lead")} className="h-8 px-3 text-xs">
        É lead
      </Button>
    </div>
  );
}

function Paginas(p: { pagina: number; total: number; aoIr: (pagina: number) => void }) {
  const ultima = Math.ceil(p.total / POR_PAGINA);
  return (
    <nav aria-label="Páginas da triagem" className="flex items-center gap-2 text-xs">
      <Button
        variante="fantasma"
        disabled={p.pagina <= 1}
        onClick={() => p.aoIr(p.pagina - 1)}
        className="h-7 px-2 text-xs"
      >
        Anterior
      </Button>
      <span className="text-muted-foreground tabular-nums">
        {p.pagina} de {ultima}
      </span>
      <Button
        variante="fantasma"
        disabled={p.pagina >= ultima}
        onClick={() => p.aoIr(p.pagina + 1)}
        className="h-7 px-2 text-xs"
      >
        Próxima
      </Button>
    </nav>
  );
}

function FalhaDaFila({ aoTentar }: { aoTentar: () => void }) {
  return (
    <div role="alert" className="flex items-center gap-3 rounded-lg border bg-card p-3 text-sm">
      <span className="text-destructive">Não foi possível carregar a triagem.</span>
      <Button variante="contorno" className="h-7 px-2 text-xs" onClick={aoTentar}>
        Tentar de novo
      </Button>
    </div>
  );
}

const RELATIVO = new Intl.RelativeTimeFormat("pt-BR", { numeric: "auto" });

function quando(iso: string): string {
  const minutos = Math.round((new Date(iso).getTime() - Date.now()) / 60_000);
  if (Math.abs(minutos) < 60) return RELATIVO.format(minutos, "minute");
  const horas = Math.round(minutos / 60);
  if (Math.abs(horas) < 24) return RELATIVO.format(horas, "hour");
  return RELATIVO.format(Math.round(horas / 24), "day");
}
