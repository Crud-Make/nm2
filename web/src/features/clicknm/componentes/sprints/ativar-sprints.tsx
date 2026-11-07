import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useAtivarSprints } from "../../api/sprints";
import type { Espaco } from "../../api/tipos";
import { hojeEmSaoPaulo } from "../../sprints";
import { CabecalhoDoCadastro } from "../cadastros/partes-do-cadastro";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { CamposDaConfig, PADRAO } from "./campos-da-config";
import { ConfigDasSprints } from "./config-das-sprints";

interface Props {
  espaco: Espaco;
  aoFechar: () => void;
}

// cria a pasta Sprints com a sprint atual e a próxima; depois de ativar, a tela vira a configuração da pasta
export function AtivarSprints({ espaco, aoFechar }: Props) {
  const ativar = useAtivarSprints(espaco.id);
  const [valores, setValores] = useState(PADRAO);
  if (ativar.isSuccess) {
    return (
      <ConfigDasSprints pastaId={ativar.data.config.pastaId} nome="Sprints" aoFechar={aoFechar} />
    );
  }
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (valores.modeloNome.trim() === "") return;
    ativar.mutate(valores);
  };
  return (
    <section
      aria-label={`Ativar Sprints em ${espaco.nome}`}
      className="flex max-w-2xl flex-col gap-4"
    >
      <CabecalhoDoCadastro titulo={`Ativar Sprints em ${espaco.nome}`} aoFechar={aoFechar} />
      <p className="text-sm text-texto-2">
        Cria a pasta Sprints com a sprint atual e a próxima. Cada sprint é uma lista.
      </p>
      <form onSubmit={enviar} className="flex flex-col gap-3">
        <CamposDaConfig
          valores={valores}
          previa={{ numero: 1, inicio: hojeEmSaoPaulo() }}
          aoMudar={setValores}
        />
        <ErroPerto texto={mensagemDoErro(ativar.error)} />
        <div>
          <Button type="submit" className="h-8" disabled={ativar.isPending}>
            Ativar Sprints
          </Button>
        </div>
      </form>
    </section>
  );
}
