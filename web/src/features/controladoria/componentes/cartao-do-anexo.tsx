import { useState, type ReactNode } from "react";

import {
  temPrevia,
  useAbrirAnexo,
  useArquivoDoAnexo,
  type Anexo,
} from "../api/anexos";
import { useTiposDeDocumento } from "../api/tipos-de-documento";
import {
  BotoesDoAnexo,
  ConfirmarApagarAnexo,
  RenomearAnexo,
} from "./acoes-do-anexo";

const ORIGEM: Record<Anexo["origem"], string> = {
  upload: "Upload",
  scanner: "Scanner",
  celular: "Celular",
  whatsapp: "WhatsApp",
  importacao: "ClickUp",
  agente: "Caco",
};
const DATA = new Intl.DateTimeFormat("pt-BR", { dateStyle: "short" });

function useRotuloDoTipo(tipo: string | undefined) {
  const tipos = useTiposDeDocumento();
  if (tipo === undefined) return undefined;
  return tipos.data?.find((t) => t.chave === tipo)?.rotulo ?? tipo;
}

const extensao = (a: Anexo) =>
  (a.nome.includes(".") ? a.nome.split(".").pop() : a.mime.split("/").pop())
    ?.slice(0, 4)
    .toUpperCase() ?? "ARQ";

// o documento como um quadrado com a prévia do conteúdo; clicar abre o arquivo inteiro
export function CartaoDoAnexo({
  pastaId,
  anexo,
  processo,
}: {
  pastaId: string;
  anexo: Anexo;
  processo?: ReactNode;
}) {
  const abrir = useAbrirAnexo();
  const tipo = useRotuloDoTipo(anexo.tipo);
  const [modo, setModo] = useState<"ver" | "renomear" | "apagar">("ver");
  const fechar = () => setModo("ver");
  return (
    <li className="group flex flex-col overflow-hidden rounded-lg border bg-card">
      <button
        type="button"
        aria-label={`Ver ${anexo.nome}`}
        onClick={() => abrir.abrir(anexo.id)}
        className="relative aspect-square w-full overflow-hidden border-b bg-muted/40 text-left"
      >
        <Previa anexo={anexo} />
      </button>
      <div className="space-y-1 p-2.5">
        {modo === "renomear" ? (
          <RenomearAnexo pastaId={pastaId} anexo={anexo} aoFechar={fechar} />
        ) : (
          <p className="truncate text-sm font-medium" title={anexo.nome}>
            {tipo ?? anexo.nome}
          </p>
        )}
        <p className="truncate text-xs text-muted-foreground">
          {tipo !== undefined && `${anexo.nome} · `}
          {DATA.format(new Date(anexo.criadoEm))} ·{" "}
          {anexo.enviadoPorNome ?? "Escritório"} ·{" "}
          <span>{ORIGEM[anexo.origem]}</span>
        </p>
        {processo}
        {abrir.isError && (
          <p role="alert" className="text-xs text-destructive">
            Não foi possível abrir o arquivo.
          </p>
        )}
        <div className="flex justify-end opacity-100 transition-opacity sm:opacity-0 sm:group-focus-within:opacity-100 sm:group-hover:opacity-100">
          <BotoesDoAnexo
            nome={anexo.nome}
            aoAbrir={() => abrir.abrir(anexo.id)}
            aoRenomear={() => setModo("renomear")}
            aoApagar={() => setModo("apagar")}
          />
        </div>
      </div>
      {modo === "apagar" && (
        <ConfirmarApagarAnexo
          pastaId={pastaId}
          anexo={anexo}
          aoFechar={fechar}
        />
      )}
    </li>
  );
}

function Previa({ anexo }: { anexo: Anexo }) {
  const { url, isError } = useArquivoDoAnexo(anexo);
  if (!temPrevia(anexo) || isError) return <Extensao anexo={anexo} />;
  if (url === undefined)
    return <span className="absolute inset-0 animate-pulse bg-muted" />;
  if (anexo.mime === "application/pdf") {
    return (
      // a primeira página do PDF, sem barra do leitor e sem roubar o clique do cartão
      <object
        data={`${url}#toolbar=0&navpanes=0&scrollbar=0&view=FitH`}
        type="application/pdf"
        aria-label={`Prévia de ${anexo.nome}`}
        tabIndex={-1}
        className="pointer-events-none absolute inset-0 h-full w-full bg-white"
      >
        <Extensao anexo={anexo} />
      </object>
    );
  }
  return (
    <img
      src={url}
      alt=""
      className="absolute inset-0 h-full w-full object-cover"
    />
  );
}

function Extensao({ anexo }: { anexo: Anexo }) {
  return (
    <span className="absolute inset-0 grid place-items-center">
      <span className="rounded-md border bg-background px-3 py-2 text-sm font-semibold tracking-wide text-muted-foreground">
        {extensao(anexo)}
      </span>
    </span>
  );
}
