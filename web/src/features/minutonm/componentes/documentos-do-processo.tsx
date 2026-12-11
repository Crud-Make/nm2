import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useDocumentos,
  useMarcarSigilo,
  useSubirDocumento,
  type DocumentoDoProcesso,
} from "../api/arquivos";
import {
  estadoDoDocumento,
  formatarDuracao,
  formatarTamanho,
  ORIGENS_DO_DOCUMENTO,
} from "../formatacao";
import { AdicionarLink } from "./adicionar-link";
import { ColarTexto } from "./colar-texto";
import { DoGoogleDrive, retornoDoDrive } from "./do-google-drive";
import { EnviarMidia } from "./enviar-midia";
import { EscolherArquivo } from "./escolher-arquivo";
import { BuscarNatJus, BuscarPNCP, EnviarPrints, MiniaturaDoPrint } from "./fontes-publicas";
import { TextoEscondido } from "./texto-escondido";

const LIMITE_PROCESSO = 100 * 1024 * 1024;

export function DocumentosDoProcesso({ contatoId }: { contatoId: string }) {
  return (
    <section aria-labelledby="titulo-documentos" className="space-y-3">
      <SubirDocumento contatoId={contatoId} />
      <ListaDosDocumentos contatoId={contatoId} />
    </section>
  );
}

type Aberto = "texto" | "link" | "midia" | "drive" | "print" | "natjus" | "pncp" | null;
const ORIGENS_NOVAS = [
  ["texto", "Colar texto"],
  ["link", "Adicionar link"],
  ["midia", "Enviar áudio ou vídeo"],
  ["drive", "Do Google Drive"],
  ["print", "Enviar prints"],
  ["natjus", "NatJus"],
  ["pncp", "PNCP"],
] as const;

// além do PDF, o advogado cola um texto, dá um link ou envia áudio ou vídeo (spec 056, itens 15 a 17)
function SubirDocumento({ contatoId }: { contatoId: string }) {
  const pdf = useSubirPdf(contatoId);
  const [aberto, setAberto] = useState<Aberto>(
    retornoDoDrive() === null ? null : "drive",
  );
  const fechar = () => setAberto(null);
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="titulo-documentos" className="text-base font-semibold">
          Documentos do processo
        </h2>
        <div className="flex flex-wrap gap-2">
          <EscolherArquivo
            rotulo="Subir PDF do processo"
            aceita="application/pdf,.pdf"
            ocupado={pdf.enviando}
            aoEscolher={pdf.escolher}
          />
          {ORIGENS_NOVAS.map(([qual, rotulo]) => (
            <Button
              key={qual}
              variante="contorno"
              aria-expanded={aberto === qual}
              onClick={() => setAberto(aberto === qual ? null : qual)}
            >
              {rotulo}
            </Button>
          ))}
        </div>
      </div>
      {aberto === "texto" && (
        <ColarTexto contatoId={contatoId} aoTerminar={fechar} />
      )}
      {aberto === "link" && (
        <AdicionarLink contatoId={contatoId} aoTerminar={fechar} />
      )}
      {aberto === "drive" && (
        <DoGoogleDrive contatoId={contatoId} aoTerminar={fechar} />
      )}
      {aberto === "midia" && (
        <EnviarMidia contatoId={contatoId} aoTerminar={fechar} />
      )}
      {aberto === "print" && <EnviarPrints contatoId={contatoId} aoTerminar={fechar} />}
      {aberto === "natjus" && <BuscarNatJus contatoId={contatoId} aoTerminar={fechar} />}
      {aberto === "pncp" && <BuscarPNCP contatoId={contatoId} aoTerminar={fechar} />}
      {pdf.aviso !== null && (
        <p role="alert" className="text-sm text-destructive">
          {pdf.aviso}
        </p>
      )}
    </>
  );
}

function useSubirPdf(contatoId: string) {
  const subir = useSubirDocumento(contatoId);
  const [grande, setGrande] = useState(false);
  const escolher = (arquivo: File) => {
    setGrande(arquivo.size > LIMITE_PROCESSO);
    if (arquivo.size <= LIMITE_PROCESSO) subir.mutate(arquivo);
  };
  let aviso: string | null = null;
  if (grande) aviso = "O PDF passa de 100 MB.";
  else if (subir.isError)
    aviso = "Não foi possível subir o PDF. Confira o arquivo e tente de novo.";
  return { escolher, enviando: subir.isPending, aviso };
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
        Suba o PDF do processo, cole um texto, adicione um link ou envie áudio
        ou vídeo para a minuta usar.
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
  const problema =
    documento.estado === "ilegivel" || documento.estado === "grande_demais";
  return (
    <li className="flex flex-wrap items-baseline gap-x-6 gap-y-1 py-2">
      {documento.origem === "print" && (
        <MiniaturaDoPrint id={documento.id} titulo={documento.titulo ?? documento.nomeArquivo} />
      )}
      <Identificacao documento={documento} />
      <p className="text-sm text-muted-foreground tabular-nums">
        {formatarTamanho(documento.tamanho)}
        {documento.paginas === undefined ? "" : ` · ${documento.paginas} pág.`}
        {documento.duracaoSeg === undefined
          ? ""
          : ` · ${formatarDuracao(documento.duracaoSeg)}`}
      </p>
      <p
        className={cn(
          "text-sm",
          problema && "font-medium text-destructive",
          documento.estado === "extraindo" && "text-muted-foreground",
        )}
      >
        {estadoDoDocumento(documento)}
      </p>
      <Sigiloso documento={documento} contatoId={contatoId} />
      <TextoEscondido documento={documento} />
      {problema && documento.motivo !== undefined && (
        <p className="w-full text-sm text-destructive">{documento.motivo}</p>
      )}
    </li>
  );
}

// título (texto colado, página do link) ou nome do arquivo; origem e, no link, o endereço
function Identificacao({ documento }: { documento: DocumentoDoProcesso }) {
  const { origem, url } = documento;
  return (
    <div className="min-w-0 flex-1">
      <p className="truncate text-sm font-medium">
        {documento.titulo ?? documento.nomeArquivo}
      </p>
      {origem !== undefined && (
        <p className="truncate text-sm text-muted-foreground">
          {ORIGENS_DO_DOCUMENTO[origem]}
          {url !== undefined && (
            <>
              {" · "}
              <a
                href={url}
                target="_blank"
                rel="noreferrer"
                className="underline"
              >
                {url}
              </a>
            </>
          )}
        </p>
      )}
    </div>
  );
}

// segredo de justiça: a minuta que usar este documento (PDF, texto, link, áudio ou vídeo) esconde nomes de terceiros da IA
function Sigiloso({ documento, contatoId }: PropsDaLinha) {
  const marcar = useMarcarSigilo(contatoId);
  return (
    <>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={documento.sigiloso === true}
          disabled={marcar.isPending}
          onChange={(e) =>
            marcar.mutate({ id: documento.id, sigiloso: e.target.checked })
          }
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
