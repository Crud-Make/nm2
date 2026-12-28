import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useCriarProximaSprint,
  useEditarConfigSprints,
  useSprintsDaPasta,
  type SprintsDaPasta,
} from "../../api/sprints";
import { formatarMedida, hojeEmSaoPaulo } from "../../sprints";
import { somarDias } from "../../tempo";
import { CabecalhoDoCadastro } from "../cadastros/partes-do-cadastro";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { CamposDaConfig, type ValoresDaConfig } from "./campos-da-config";

interface Props {
  pastaId: string;
  nome: string;
  aoFechar: () => void;
}

// a configuração da pasta de sprints: vale para as sprints criadas daqui em diante
export function ConfigDasSprints(p: Props) {
  const consulta = useSprintsDaPasta(p.pastaId);
  return (
    <section aria-label={`Sprints de ${p.nome}`} className="flex max-w-2xl flex-col gap-4">
      <CabecalhoDoCadastro titulo={`Sprints de ${p.nome}`} aoFechar={p.aoFechar} />
      <AvisoDeFalha consulta={consulta} />
      {consulta.isPending ? (
        <Carregando rotulo="Carregando as sprints">
          <Esqueleto className="h-60 w-full" />
        </Carregando>
      ) : consulta.isLoadingError ? (
        <EstadoErro
          mensagem="Não foi possível carregar a configuração das sprints."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <Formulario key={consulta.data.config.atualizadoEm} {...p} dados={consulta.data} />
      )}
    </section>
  );
}

function valoresDe({ config: c }: SprintsDaPasta): ValoresDaConfig {
  return {
    duracaoSemanas: c.duracaoSemanas,
    diaInicio: c.diaInicio,
    modeloNome: c.modeloNome,
    medida: c.medida,
    pularNaoUteis: c.pularNaoUteis,
    aoFechar: c.aoFechar,
    painelPorSprint: c.painelPorSprint,
  };
}

function Formulario(p: Props & { dados: SprintsDaPasta }) {
  const [valores, setValores] = useState(() => valoresDe(p.dados));
  const editar = useEditarConfigSprints(p.pastaId);
  const ultima = p.dados.sprints.at(-1);
  const previa = ultima
    ? { numero: ultima.numero + 1, inicio: somarDias(ultima.fim, 1) }
    : { numero: 1, inicio: hojeEmSaoPaulo() };
  const salvar = (e: FormEvent) => {
    e.preventDefault();
    if (valores.modeloNome.trim() === "") return;
    editar.mutate(valores);
  };
  return (
    <>
      <form onSubmit={salvar} className="flex flex-col gap-3">
        <CamposDaConfig valores={valores} previa={previa} aoMudar={setValores} />
        <ErroPerto texto={mensagemDoErro(editar.error)} />
        <div className="flex items-center gap-3">
          <Button type="submit" className="h-8" disabled={editar.isPending}>
            Salvar configuração
          </Button>
          {editar.isSuccess && (
            <span role="status" className="text-sm text-texto-2">
              Salvo. Vale para as próximas sprints.
            </span>
          )}
        </div>
      </form>
      <Resumo {...p} />
    </>
  );
}

function Resumo(p: Props & { dados: SprintsDaPasta }) {
  const proxima = useCriarProximaSprint(p.pastaId);
  const { velocidade, config, sprints } = p.dados;
  return (
    <div className="flex flex-col gap-2 border-t pt-3 text-sm">
      <p>
        <span className="text-texto-2">Velocidade (média do concluído nas 3 últimas):</span>{" "}
        <span className="tabular-nums">
          {velocidade === null
            ? "sem sprint fechada ainda"
            : formatarMedida(velocidade, config.medida)}
        </span>
      </p>
      {sprints.length === 0 && <EstadoVazio titulo="Nenhuma sprint nesta pasta" />}
      <div className="flex items-center gap-3">
        <Button
          variante="contorno"
          className="h-8"
          disabled={proxima.isPending}
          onClick={() => proxima.mutate()}
        >
          Criar próxima sprint
        </Button>
        {proxima.isSuccess && (
          <span role="status" className="text-texto-2">
            {proxima.data.nome} criada
          </span>
        )}
      </div>
      <ErroPerto texto={mensagemDoErro(proxima.error)} />
    </div>
  );
}
