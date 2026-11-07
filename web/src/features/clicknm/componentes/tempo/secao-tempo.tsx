import { useState } from "react";

import { Button } from "@/ui/button";

import { useEquipe } from "../../api/arvore";
import { useEu } from "../../api/comentarios";
import {
  useCronometro,
  useIniciarCronometro,
  useLancarTempo,
  usePararCronometro,
} from "../../api/tempo";
import type { TarefaCompleta } from "../../api/tipos";
import { formatarCorrendo, segundosDesde } from "../../tempo";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { FormularioDeTempo, type DadosDoTempo } from "./formulario-de-tempo";
import { Lancamentos } from "./lancamentos";
import { PorPessoa, TotaisDoTempo } from "./totais-do-tempo";
import { useAgora } from "./use-agora";

// seção Tempo do painel da tarefa (055-G, itens 47 a 50)
export function SecaoTempo({ tarefa }: { tarefa: TarefaCompleta }) {
  const eu = useEu();
  const gestor = eu.data !== undefined && eu.data.papel !== "atendente";
  return (
    <section aria-label="Tempo" className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-[13px] font-medium">Tempo</h3>
        <BotaoDoCronometro tarefa={tarefa} />
      </div>
      <TotaisDoTempo tempo={tarefa.tempo} />
      <PorPessoa tarefa={tarefa} />
      <NovoLancamento tarefaId={tarefa.id} euId={eu.data?.id} gestor={gestor} />
      <Lancamentos tarefaId={tarefa.id} euId={eu.data?.id} gestor={gestor} />
    </section>
  );
}

// um ativo por pessoa: iniciar aqui para o que corre em outra tarefa
function BotaoDoCronometro({ tarefa }: { tarefa: TarefaCompleta }) {
  const ativo = useCronometro();
  const iniciar = useIniciarCronometro(tarefa.id);
  const parar = usePararCronometro();
  const inicio = ativo.data?.tarefa.id === tarefa.id ? ativo.data.inicio : undefined;
  const outra =
    ativo.data != null && inicio === undefined ? ativo.data.tarefa.descricao : undefined;
  return (
    <div className="flex flex-col items-end gap-1">
      {inicio === undefined ? (
        <Button
          variante="contorno"
          className="h-7 px-3 text-xs"
          disabled={iniciar.isPending || ativo.isPending}
          onClick={() => iniciar.mutate()}
        >
          Iniciar cronômetro
        </Button>
      ) : (
        <Correndo inicio={inicio} parando={parar.isPending} aoParar={() => parar.mutate()} />
      )}
      {outra !== undefined && (
        <span className="max-w-60 truncate text-xs text-muted-foreground">
          Iniciar aqui para o de {outra}
        </span>
      )}
      <ErroPerto texto={mensagemDoErro(iniciar.error ?? parar.error)} />
    </div>
  );
}

function Correndo(p: { inicio: string; parando: boolean; aoParar: () => void }) {
  const agora = useAgora();
  return (
    <div className="flex items-center gap-2">
      <span className="text-[13px] font-medium tabular-nums">
        {formatarCorrendo(segundosDesde(p.inicio, agora))}
      </span>
      <Button
        variante="contorno"
        className="h-7 px-3 text-xs"
        disabled={p.parando}
        onClick={p.aoParar}
      >
        Parar cronômetro
      </Button>
    </div>
  );
}

function AbrirLancamento({ aoAbrir }: { aoAbrir: () => void }) {
  return (
    <Button variante="fantasma" className="h-7 self-start px-2 text-xs" onClick={aoAbrir}>
      Lançar tempo
    </Button>
  );
}

function NovoLancamento(p: { tarefaId: string; euId: string | undefined; gestor: boolean }) {
  const [aberto, setAberto] = useState(false);
  const [chave, setChave] = useState(() => crypto.randomUUID());
  const lancar = useLancarTempo(p.tarefaId);
  const equipe = useEquipe();
  if (!aberto) return <AbrirLancamento aoAbrir={() => setAberto(true)} />;
  // a mesma chave enquanto o formulário está aberto: repetir o envio não lança duas vezes
  const enviar = (d: DadosDoTempo) => {
    const { notas, ...resto } = d;
    lancar.mutate(
      { corpo: notas === "" ? resto : { ...resto, notas }, chave },
      {
        onSuccess: () => {
          setChave(crypto.randomUUID());
          setAberto(false);
        },
      },
    );
  };
  return (
    <FormularioDeTempo
      key={chave}
      pessoas={p.gestor ? equipe.data : undefined}
      euId={p.euId}
      pendente={lancar.isPending}
      erro={lancar.error}
      rotulo="Lançar tempo"
      aoEnviar={enviar}
      aoCancelar={() => setAberto(false)}
    />
  );
}
