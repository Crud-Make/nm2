import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useApagarPerfil, type PerfilEscrita } from "../api/perfis";
import { formatarDataHora } from "../formatacao";
import { EXTENSOES, FORMALIDADES } from "./rascunho-do-perfil";

const pecas = (total: number) =>
  total === 0
    ? "sem peças de exemplo"
    : total === 1
      ? "1 peça"
      : `${total} peças`;

export function LinhaDoPerfil({
  perfil,
  aoEditar,
}: {
  perfil: PerfilEscrita;
  aoEditar: () => void;
}) {
  const [confirmando, setConfirmando] = useState(false);
  return (
    <li className="flex flex-wrap items-center gap-x-6 gap-y-1 py-2">
      <ResumoDoPerfil perfil={perfil} />
      <Button
        variante="fantasma"
        className="h-8"
        aria-label={`Editar ${perfil.nome}`}
        onClick={aoEditar}
      >
        Editar
      </Button>
      {confirmando ? (
        <ConfirmarApagar
          perfil={perfil}
          aoManter={() => setConfirmando(false)}
        />
      ) : (
        <Button
          variante="fantasma"
          className="h-8"
          aria-label={`Apagar ${perfil.nome}`}
          onClick={() => setConfirmando(true)}
        >
          Apagar
        </Button>
      )}
    </li>
  );
}

function ResumoDoPerfil({ perfil }: { perfil: PerfilEscrita }) {
  return (
    <>
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">{perfil.nome}</p>
        <p className="text-sm text-muted-foreground">
          {FORMALIDADES[perfil.campos.formalidade]} ·{" "}
          {EXTENSOES[perfil.campos.extensao]} · {pecas(perfil.pecaIds.length)}
        </p>
      </div>
      <p className="text-sm text-muted-foreground tabular-nums">
        {formatarDataHora(perfil.atualizadoEm)}
      </p>
    </>
  );
}

// as minutas que usaram o perfil ficam; as peças continuam em Meu estilo
function ConfirmarApagar({
  perfil,
  aoManter,
}: {
  perfil: PerfilEscrita;
  aoManter: () => void;
}) {
  const apagar = useApagarPerfil();
  return (
    <div
      role="group"
      aria-label="Confirmar apagar"
      className="w-full space-y-2 py-1 text-sm"
    >
      <p>
        Some o perfil “{perfil.nome}”. As minutas que o usaram ficam, e as peças
        continuam em Meu estilo.
      </p>
      <div className="flex gap-1">
        <Button
          variante="contorno"
          className="h-8 text-destructive"
          disabled={apagar.isPending}
          onClick={() => apagar.mutate(perfil.id)}
        >
          {apagar.isPending ? "Apagando…" : "Apagar perfil"}
        </Button>
        <Button variante="fantasma" className="h-8" onClick={aoManter}>
          Manter
        </Button>
      </div>
      {apagar.isError && (
        <p role="alert" className="text-destructive">
          {ehStatus(apagar.error, 404)
            ? "Este perfil já foi apagado."
            : "Não foi possível apagar. Tente de novo."}
        </p>
      )}
    </div>
  );
}
