import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useProporPerfil, type CamposPerfil } from "../api/perfis";
import { detalheDoErro } from "../api/problema";
import { PecasDoPerfil } from "./pecas-do-perfil";
import { MAXIMO_DE_PECAS } from "./rascunho-do-perfil";

const MINIMO_DE_PECAS = 3;

// 422 (peça que não serve) e 503 (IA fora ou proposta inválida) trazem o motivo no detail
function mensagemDoErro(erro: unknown): string {
  const detalhe = detalheDoErro(erro);
  if (ehStatus(erro, 422))
    return detalhe ?? "Alguma peça escolhida não pode ser lida.";
  if (ehStatus(erro, 503))
    return detalhe ?? "A proposta não saiu agora. Tente de novo.";
  if (ehStatus(erro, 429))
    return "Muitos pedidos seguidos. Espere um minuto e peça de novo.";
  return "Não foi possível propor o perfil. Tente de novo.";
}

interface Props {
  aoPropor: (campos: CamposPerfil, pecaIds: string[]) => void;
  aoCancelar: () => void;
}

// "Criar com IA": lê de 3 a 10 peças prontas e preenche o formulário; nada é salvo até você salvar
export function CriarComIA({ aoPropor, aoCancelar }: Props) {
  const propor = useProporPerfil();
  const [marcados, setMarcados] = useState<string[]>([]);
  const faltam = MINIMO_DE_PECAS - marcados.length;
  return (
    <div className="max-w-2xl space-y-4">
      <p className="text-sm text-texto-2">
        Escolha de {MINIMO_DE_PECAS} a {MAXIMO_DE_PECAS} peças suas. A proposta
        preenche o formulário para você ajustar antes de salvar.
      </p>
      <PecasDoPerfil
        legenda="Peças para ler"
        marcados={marcados}
        aoMudar={setMarcados}
        soProntas
      />
      {faltam > 0 && (
        <p className="text-sm text-muted-foreground">
          Marque mais {faltam} {faltam === 1 ? "peça" : "peças"}.
        </p>
      )}
      {propor.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(propor.error)}
        </p>
      )}
      <div className="flex gap-2">
        <Button
          disabled={faltam > 0 || propor.isPending}
          onClick={() =>
            propor.mutate(marcados, {
              onSuccess: (campos) => aoPropor(campos, marcados),
            })
          }
        >
          {propor.isPending ? "Lendo as peças…" : "Propor perfil"}
        </Button>
        <Button variante="fantasma" onClick={aoCancelar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}
