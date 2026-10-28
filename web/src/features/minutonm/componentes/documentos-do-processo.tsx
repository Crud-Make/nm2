import { cn } from "cn";
import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useDocumentos,
  useMarcarSigilo,
  useSubirDocumento,
  type DocumentoDoProcesso,
} from "../api/arquivos";
import { ESTADOS_DO_DOCUMENTO, formatarTamanho } from "../formatacao";
import { EscolherArquivo } from "./escolher-arquivo";

const LIMITE_PROCESSO = 100 * 1024 * 1024;

export function DocumentosDoProcesso({ contatoId }: { contatoId: string }) {
  return (
    <section aria-labelledby="titulo-documentos" className="space-y-3">
      <SubirDocumento contatoId={contatoId} />
      <ListaDosDocumentos contatoId={contatoId} />
    </section>
  );
}

function SubirDocumento({ contatoId }: { contatoId: string }) {
  const subir = useSubirDocumento(contatoId);
  const [grande, setGrande] = useState(false);
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="titulo-documentos" className="text-base font-semibold">
          Documentos do processo
        </h2>
        <EscolherArquivo
          rotulo="Subir PDF do processo"
          aceita="application/pdf,.pdf"
          ocupado={subir.isPending}
          aoEscolher={(arquivo) => {
            setGrande(arquivo.size > LIMITE_PROCESSO);
            if (arquivo.size <= LIMITE_PROCESSO) subir.mutate(arquivo);
          }}
        />
      </div>
      {grande && <p className="text-sm text-destructive">O PDF passa de 100 MB.</p>}
      {subir.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível subir o PDF. Confira o arquivo e tente de novo.
        </p>
      )}
    </>
  );
}

function ListaDosDocumentos({ contatoId }: { contatoId: string }) {
  const consulta = useDocumentos(contatoId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os documentos">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os documentos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum documento deste cliente">
        Suba o PDF do processo para a minuta usar o texto dele.
      </EstadoVazio>
    );
  }
  return (
    <ul className="divide-y border-y">
      {consulta.data.map((d) => (
        <LinhaDoDocumento key={d.id} documento={d} contatoId={contatoId} />
      ))}
    </ul>
  );
}

interface PropsDaLinha {
  documento: DocumentoDoProcesso;
  contatoId: string;
}

function LinhaDoDocumento({ documento, contatoId }: PropsDaLinha) {
  const problema = documento.estado === "ilegivel" || documento.estado === "grande_demais";
  return (
    <li className="flex flex-wrap items-baseline gap-x-6 gap-y-1 py-2">
      <p className="min-w-0 flex-1 truncate text-sm font-medium">{documento.nomeArquivo}</p>
      <p className="text-sm text-muted-foreground tabular-nums">
        {formatarTamanho(documento.tamanho)}
        {documento.paginas === undefined ? "" : ` · ${documento.paginas} pág.`}
      </p>
      <p
        className={cn(
          "text-sm",
          problema && "font-medium text-destructive",
          documento.estado === "extraindo" && "text-muted-foreground",
        )}
      >
        {ESTADOS_DO_DOCUMENTO[documento.estado]}
      </p>
      <Sigiloso documento={documento} contatoId={contatoId} />
      {problema && documento.motivo !== undefined && (
        <p className="w-full text-sm text-destructive">{documento.motivo}</p>
      )}
    </li>
  );
}

// segredo de justiça: a minuta que usar este PDF esconde nomes de terceiros da IA
function Sigiloso({ documento, contatoId }: PropsDaLinha) {
  const marcar = useMarcarSigilo(contatoId);
  return (
    <>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={documento.sigiloso === true}
          disabled={marcar.isPending}
          onChange={(e) => marcar.mutate({ id: documento.id, sigiloso: e.target.checked })}
        />
        Sigiloso
      </label>
      {marcar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível mudar o sigilo. Tente de novo.
        </p>
      )}
    </>
  );
}
