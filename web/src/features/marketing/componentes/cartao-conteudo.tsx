import { Button } from "@/ui/button";

import {
  CANAIS,
  FORMATOS,
  PASSOS,
  SITUACOES,
  formatarDia,
  type Conteudo,
  type Situacao,
} from "../rotulos";

const TOM: Record<Situacao, string> = {
  ideia: "text-muted-foreground",
  em_producao: "text-primary",
  aguardando_revisao: "text-amber-800 dark:text-amber-300",
  publicado: "text-emerald-700 dark:text-emerald-400",
  arquivado: "text-muted-foreground",
};

function Meta({ conteudo }: { conteudo: Conteudo }) {
  const partes = [
    CANAIS[conteudo.canal],
    FORMATOS[conteudo.formato],
    conteudo.tema,
    conteudo.publicadoEm === undefined ? undefined : formatarDia(conteudo.publicadoEm),
  ].filter((parte): parte is string => parte !== undefined && parte !== "");
  return <p className="truncate text-[11px] text-muted-foreground">{partes.join(" · ")}</p>;
}

function Faixa({ conteudo }: { conteudo: Conteudo }) {
  if (conteudo.situacao === "publicado" && conteudo.conferidoEm !== undefined) {
    return (
      <p className="text-[11px] text-emerald-700 dark:text-emerald-400">
        Conferido em {formatarDia(conteudo.conferidoEm)}
      </p>
    );
  }
  if (conteudo.situacao === "aguardando_revisao") {
    return (
      <p className="text-[11px] text-amber-800 dark:text-amber-300">
        Esperando alguém conferir antes de ir ao ar
      </p>
    );
  }
  return null;
}

interface AcoesProps {
  conteudo: Conteudo;
  movendo: boolean;
  aoEditar: () => void;
  aoConferir: () => void;
  aoMover: (situacao: Situacao) => void;
}

function Passos(p: Pick<AcoesProps, "conteudo" | "movendo" | "aoMover">) {
  return PASSOS[p.conteudo.situacao].map((passo) => (
    <Button
      key={passo.para}
      variante="fantasma"
      className="h-7 px-2 text-xs"
      disabled={p.movendo}
      onClick={() => p.aoMover(passo.para)}
    >
      {passo.rotulo}
    </Button>
  ));
}

function Acoes(p: AcoesProps) {
  const c = p.conteudo;
  return (
    // ações numa linha só, à direita; a situação abre a fila
    <div className="flex shrink-0 flex-wrap items-center justify-end gap-1">
      <span className={`mr-1 w-32 text-right text-[11px] ${TOM[c.situacao]}`}>
        {SITUACOES[c.situacao]}
      </span>
      <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoEditar}>
        Editar
      </Button>
      <Passos conteudo={c} movendo={p.movendo} aoMover={p.aoMover} />
      {c.situacao === "aguardando_revisao" && (
        <Button variante="contorno" className="h-7 px-2 text-xs" onClick={p.aoConferir}>
          Conferi, pode publicar
        </Button>
      )}
      {c.situacao !== "arquivado" && (
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          disabled={p.movendo}
          onClick={() => p.aoMover("arquivado")}
        >
          Arquivar
        </Button>
      )}
      {c.situacao === "publicado" && c.link !== undefined && (
        <a
          href={c.link}
          target="_blank"
          rel="noopener noreferrer"
          className="text-[11px] text-primary hover:underline"
        >
          Abrir
        </a>
      )}
    </div>
  );
}

export function CartaoConteudo(p: AcoesProps) {
  return (
    <article
      aria-label={p.conteudo.titulo}
      className="flex items-center gap-3 px-3 py-1.5 hover:bg-pairar"
    >
      <div className="min-w-0 flex-1">
        <p className="truncate text-[13px] font-medium">{p.conteudo.titulo}</p>
        <Meta conteudo={p.conteudo} />
        <Faixa conteudo={p.conteudo} />
      </div>
      <Acoes {...p} />
    </article>
  );
}
