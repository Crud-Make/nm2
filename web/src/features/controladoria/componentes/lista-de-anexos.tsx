import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAbrirAnexo, useAnexos, type Anexo } from "../api/anexos";
import { BotoesDoAnexo, ConfirmarApagarAnexo, RenomearAnexo } from "./acoes-do-anexo";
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
export function ListaDeAnexos({ pastaId }: { pastaId: string }) {
  const anexos = useAnexos(pastaId);
  const [enviando, setEnviando] = useState(false);
  return (
    <section aria-labelledby="titulo-anexos" className="space-y-3 rounded-xl border bg-card p-4">
      <div className="flex items-center justify-between gap-2">
        <h2 id="titulo-anexos" className="text-sm font-semibold">
          Anexos
        </h2>
        <Button variante="contorno" className="h-8" onClick={() => setEnviando(true)}>
          <Icone nome="enviar" classe="size-3.5" /> Anexar
        </Button>
      </div>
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
        <p className="py-2 text-sm text-muted-foreground">Nenhum documento anexado ainda.</p>
      ) : (
        <ul className="space-y-2">
          {anexos.data.map((a) => (
            <LinhaDoAnexo key={a.id} pastaId={pastaId} anexo={a} />
          ))}
        </ul>
      )}
      {enviando && <EnviarAnexo pastaId={pastaId} aoFechar={() => setEnviando(false)} />}
    </section>
  );
}

function LinhaDoAnexo({ pastaId, anexo }: { pastaId: string; anexo: Anexo }) {
  const abrir = useAbrirAnexo();
  const [modo, setModo] = useState<"ver" | "renomear" | "apagar">("ver");
  const fechar = () => setModo("ver");
  return (
    <li className="flex items-center justify-between gap-2 rounded-md border p-2">
      <div className="min-w-0 flex-1">
        {modo === "renomear" ? (
          <RenomearAnexo pastaId={pastaId} anexo={anexo} aoFechar={fechar} />
        ) : (
          <p className="truncate text-xs font-medium">{anexo.nome}</p>
        )}
        <p className="text-[11px] text-muted-foreground">
          {DATA.format(new Date(anexo.criadoEm))} · {anexo.enviadoPorNome ?? "Escritório"} ·{" "}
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
        aoAbrir={() => abrir.mutate(anexo.id)}
        aoRenomear={() => setModo("renomear")}
        aoApagar={() => setModo("apagar")}
      />
      {modo === "apagar" && (
        <ConfirmarApagarAnexo pastaId={pastaId} anexo={anexo} aoFechar={fechar} />
      )}
    </li>
  );
}
