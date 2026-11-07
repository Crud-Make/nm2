import { useEquipe } from "../../api/arvore";
import { useGravarEstimativas, type TempoDaTarefa } from "../../api/tempo";
import type { TarefaCompleta } from "../../api/tipos";
import { formatarDuracao } from "../../tempo";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { CampoNumero } from "../painel/campo-numero";

const estimativa = (min: number | undefined) =>
  min === undefined ? "sem estimativa" : formatarDuracao(min * 60);

export function TotaisDoTempo({ tempo }: { tempo: TempoDaTarefa }) {
  return (
    <dl className="grid grid-cols-[128px_1fr] gap-x-2 gap-y-1 text-[13px]">
      <dt className="text-muted-foreground">Lançado</dt>
      <dd className="tabular-nums">
        <span className="font-medium">{formatarDuracao(tempo.lancadoSeg)}</span>
        <span className="text-muted-foreground">
          {" "}
          · com subtarefas {formatarDuracao(tempo.lancadoComSubtarefasSeg)}
        </span>
      </dd>
      <dt className="text-muted-foreground">Estimativa</dt>
      <dd className="tabular-nums">
        <span className="font-medium">{estimativa(tempo.estimativaMin)}</span>
        <span className="text-muted-foreground">
          {" "}
          · com subtarefas {estimativa(tempo.estimativaComSubtarefasMin)}
        </span>
      </dd>
    </dl>
  );
}

interface Linha {
  id: string;
  nome: string;
  responsavel: boolean;
  lancadoSeg: number;
  estimativaMin?: number;
}

// responsáveis primeiro (os únicos que levam estimativa), depois quem lançou tempo
function linhasDe(tarefa: TarefaCompleta, nomes: Map<string, string>): Linha[] {
  const dados = new Map(tarefa.tempo.porPessoa.map((x) => [x.usuarioId, x]));
  const ids = [
    ...new Set([
      ...(tarefa.responsaveis ?? []).map((r) => r.id),
      ...tarefa.tempo.porPessoa.map((x) => x.usuarioId),
    ]),
  ];
  const responsaveis = new Set((tarefa.responsaveis ?? []).map((r) => r.id));
  return ids.map((id) => ({
    id,
    nome: nomes.get(id) ?? "Pessoa fora da equipe",
    responsavel: responsaveis.has(id),
    lancadoSeg: dados.get(id)?.lancadoSeg ?? 0,
    estimativaMin: dados.get(id)?.estimativaMin,
  }));
}

export function PorPessoa({ tarefa }: { tarefa: TarefaCompleta }) {
  const equipe = useEquipe();
  const gravar = useGravarEstimativas(tarefa.id);
  const nomes = new Map([
    ...(equipe.data ?? []).map((m): [string, string] => [m.id, m.nome]),
    ...(tarefa.responsaveis ?? []).map((r): [string, string] => [r.id, r.nome]),
  ]);
  const linhas = linhasDe(tarefa, nomes);
  if (linhas.length === 0) {
    return (
      <p className="text-[13px] text-muted-foreground">
        Defina os responsáveis para estimar o tempo por pessoa.
      </p>
    );
  }
  // o PUT troca a lista inteira: manda as dos outros responsáveis junto
  const mudar = (id: string, minutos: number | null) => {
    const itens = linhas
      .filter((l) => l.responsavel)
      .flatMap((l) => {
        const m = l.id === id ? minutos : l.estimativaMin;
        return m == null ? [] : [{ usuarioId: l.id, minutos: m }];
      });
    gravar.mutate(itens);
  };
  return (
    <div className="flex flex-col gap-1">
      <TabelaPorPessoa linhas={linhas} aoMudar={mudar} />
      <ErroPerto texto={mensagemDoErro(gravar.error)} />
    </div>
  );
}

function TabelaPorPessoa(p: {
  linhas: Linha[];
  aoMudar: (id: string, min: number | null) => void;
}) {
  return (
    <table className="w-full text-[13px]">
      <thead>
        <tr className="text-left text-xs text-muted-foreground">
          <th className="py-1 font-normal">Pessoa</th>
          <th className="py-1 text-right font-normal">Lançado</th>
          <th className="py-1 pl-3 font-normal">Estimativa (min)</th>
        </tr>
      </thead>
      <tbody>
        {p.linhas.map((l) => (
          <tr key={`${l.id}:${l.estimativaMin ?? ""}`} className="border-t">
            <td className="py-1">{l.nome}</td>
            <td className="py-1 text-right tabular-nums">{formatarDuracao(l.lancadoSeg)}</td>
            <td className="py-1 pl-3">
              {l.responsavel ? (
                <CampoNumero
                  rotulo={`Estimativa de ${l.nome} em minutos`}
                  valor={l.estimativaMin}
                  min={1}
                  max={100000}
                  aoGravar={(min) => p.aoMudar(l.id, min)}
                />
              ) : (
                <span className="text-muted-foreground">não é responsável</span>
              )}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
