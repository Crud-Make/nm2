import { useState } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useTimbrado, useTrocarTimbrado } from "../api/arquivos";
import { EscolherArquivo } from "./escolher-arquivo";

const LIMITE_TIMBRADO = 2 * 1024 * 1024;

// só o admin vê: a identidade visual do escritório é dele (contrato, PUT /v1/timbrado)
export function Timbrado() {
  const consulta = useTimbrado();
  return (
    <section aria-labelledby="titulo-timbrado" className="space-y-3">
      <h2 id="titulo-timbrado" className="text-base font-semibold">
        Timbrado
      </h2>
      <p className="text-sm text-muted-foreground">
        Imagem do cabeçalho que vai no editor e no .docx exportado. PNG ou JPEG,
        até 2 MB.
      </p>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo o timbrado">
          <Esqueleto className="h-20 w-full max-w-xl" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler o timbrado."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data === null ? (
        <p className="text-sm">O escritório ainda não tem timbrado.</p>
      ) : (
        <img
          src={consulta.data}
          alt="Timbrado atual do escritório"
          className="max-h-32 max-w-xl border object-contain"
        />
      )}
      <TrocarTimbrado temAtual={typeof consulta.data === "string"} />
    </section>
  );
}

function TrocarTimbrado({ temAtual }: { temAtual: boolean }) {
  const trocar = useTrocarTimbrado();
  const [grande, setGrande] = useState(false);
  return (
    <div className="space-y-2">
      <EscolherArquivo
        rotulo={temAtual ? "Trocar timbrado" : "Subir timbrado"}
        aceita="image/png,image/jpeg"
        ocupado={trocar.isPending}
        aoEscolher={(arquivo) => {
          setGrande(arquivo.size > LIMITE_TIMBRADO);
          if (arquivo.size <= LIMITE_TIMBRADO) trocar.mutate(arquivo);
        }}
      />
      {grande && (
        <p className="text-sm text-destructive">A imagem passa de 2 MB.</p>
      )}
      {trocar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível gravar. Use PNG ou JPEG de até 2 MB.
        </p>
      )}
    </div>
  );
}
