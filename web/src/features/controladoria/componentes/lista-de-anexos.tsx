import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAbrirAnexo, useAnexos, type Anexo } from "../api/anexos";
import { useTiposDeDocumento } from "../api/tipos-de-documento";
import {
  BotoesDoAnexo,
  ConfirmarApagarAnexo,
  RenomearAnexo,
} from "./acoes-do-anexo";
import { EnviarAnexo } from "./enviar-anexo";
import { Icone } from "./icones";

const ORIGEM: Record<Anexo["origem"], string> = {
  upload: "Upload",
  scanner: "Scanner",
  celular: "Celular",
  whatsapp: "WhatsApp",
};
const DATA = new Intl.DateTimeFormat("pt-BR", { dateStyle: "short" });

// cartão "Anexos" da aba (ClientePastaPage.tsx:440-480 e DemandaDoCliente.tsx:139-230 do NM ONE)
export function ListaDeAnexos({
  pastaId,
  escanear,
}: {
  pastaId: string;
  // o scanner de features/documentos, montado pela rota com a pasta já escolhida
  escanear?: (aoFechar: () => void) => ReactNode;
}) {
  const anexos = useAnexos(pastaId);
  const [enviando, setEnviando] = useState(false);
  const [escaneando, setEscaneando] = useState(false);
  return (
    <section aria-labelledby="titulo-anexos" className="space-y-3">
      <div className="flex items-center justify-between gap-2">
        <h2 id="titulo-anexos" className="text-sm font-semibold">
          Anexos
        </h2>
        <span className="flex gap-2">
          {escanear !== undefined && (
            <Button
              variante="contorno"
              className="h-8"
              onClick={() => setEscaneando(true)}
            >
              Escanear
            </Button>
          )}
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => setEnviando(true)}
          >
            <Icone nome="enviar" classe="size-3.5" /> Anexar
          </Button>
        </span>
      </div>
      {escaneando && escanear?.(() => setEscaneando(false))}
      {anexos.isPending ? (
        <Carregando rotulo="Carregando anexos">
          <Esqueleto className="h-10" />
          <Esqueleto className="mt-2 h-10" />
        </Carregando>
      ) : anexos.isError ? (
        <EstadoErro
          mensagem="Não foi possível carregar os anexos. Tente de novo."
          aoTentar={() => void anexos.refetch()}
        />
      ) : anexos.data.length === 0 ? (
        <p className="py-2 text-sm text-muted-foreground">
          Nenhum documento anexado ainda.
        </p>
      ) : (
        <ul className="divide-y rounded-lg border">
          {anexos.data.map((a) => (
            <LinhaDoAnexo key={a.id} pastaId={pastaId} anexo={a} />
          ))}
        </ul>
      )}
      {enviando && (
        <EnviarAnexo pastaId={pastaId} aoFechar={() => setEnviando(false)} />
      )}
    </section>
  );
}

function useRotuloDoTipo(tipo: string | undefined) {
  const tipos = useTiposDeDocumento();
  if (tipo === undefined) return undefined;
  return tipos.data?.find((t) => t.chave === tipo)?.rotulo ?? tipo;
}

function LinhaDoAnexo({ pastaId, anexo }: { pastaId: string; anexo: Anexo }) {
  const abrir = useAbrirAnexo();
  const tipo = useRotuloDoTipo(anexo.tipo);
  const [modo, setModo] = useState<"ver" | "renomear" | "apagar">("ver");
  const fechar = () => setModo("ver");
  return (
    <li className="flex items-center justify-between gap-3 px-3 py-2">
      <Icone
        nome={anexo.mime.startsWith("image/") ? "grade" : "prancheta"}
        classe="size-4 shrink-0 text-muted-foreground"
      />
      <div className="min-w-0 flex-1">
        {modo === "renomear" ? (
          <RenomearAnexo pastaId={pastaId} anexo={anexo} aoFechar={fechar} />
        ) : (
          <p className="truncate text-sm">{anexo.nome}</p>
        )}
        <p className="text-xs text-muted-foreground">
          {tipo ?? "Sem tipo"} · {DATA.format(new Date(anexo.criadoEm))} ·{" "}
          {anexo.enviadoPorNome ?? "Escritório"} ·{" "}
          <span className="rounded border px-1">{ORIGEM[anexo.origem]}</span>
        </p>
        {abrir.isError && (
          <p role="alert" className="text-xs text-destructive">
            Não foi possível abrir o arquivo.
          </p>
        )}
      </div>
      <BotoesDoAnexo
        nome={anexo.nome}
        aoAbrir={() => abrir.abrir(anexo.id)}
        aoRenomear={() => setModo("renomear")}
        aoApagar={() => setModo("apagar")}
      />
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
