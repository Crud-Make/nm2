import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useEquipe } from "../../api/arvore";
import { useEu } from "../../api/comentarios";
import { useExportarFolha, useFolha, type FiltroDaFolha } from "../../api/tempo";
import { formatarDuracao, rotuloDaSemana, somarDias } from "../../tempo";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { TabelaDaFolha } from "./tabela-da-folha";

interface Props {
  filtro: FiltroDaFolha;
  aoMudar: (filtro: FiltroDaFolha) => void;
  aoAbrirTarefa: (id: string) => void;
}

type Folha = NonNullable<ReturnType<typeof useFolha>["data"]>;

function baixar(arquivo: Blob, nome: string) {
  const url = URL.createObjectURL(arquivo);
  const a = document.createElement("a");
  a.href = url;
  a.download = nome;
  a.click();
  // revogar no mesmo tique cancela o download no Safari e no Firefox
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// folha da semana, de segunda a domingo; o gestor escolhe a pessoa (055-G, item 51)
export function FolhaDeHoras(p: Props) {
  const folha = useFolha(p.filtro);
  return (
    <section aria-label="Folha de horas" className="flex flex-col gap-4">
      <h2 className="text-base font-medium">Folha de horas</h2>
      <EscolherPessoa {...p} />
      <Conteudo {...p} folha={folha} />
    </section>
  );
}

function EscolherPessoa(p: Props) {
  const eu = useEu();
  const equipe = useEquipe();
  if (eu.data === undefined || eu.data.papel === "atendente" || equipe.data === undefined) {
    return null;
  }
  return (
    <select
      aria-label="Pessoa"
      value={p.filtro.usuarioId ?? eu.data.id}
      onChange={(e) => p.aoMudar({ ...p.filtro, usuarioId: e.target.value })}
      className="h-8 w-64 rounded-md border border-input bg-card px-2 text-[13px]"
    >
      {equipe.data.map((m) => (
        <option key={m.id} value={m.id}>
          {m.nome}
        </option>
      ))}
    </select>
  );
}

function Conteudo(p: Props & { folha: ReturnType<typeof useFolha> }) {
  const { folha } = p;
  if (folha.isPending) {
    return (
      <Carregando rotulo="Carregando a folha de horas">
        <Esqueleto className="h-8 w-80" />
        <Esqueleto className="mt-3 h-48" />
      </Carregando>
    );
  }
  if (folha.isError) {
    if (ehStatus(folha.error, 403)) {
      return <EstadoVazio titulo="Só o gestor vê a folha de outra pessoa da equipe" />;
    }
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a folha de horas."
        aoTentar={() => void folha.refetch()}
      />
    );
  }
  return <Semana {...p} dados={folha.data} />;
}

function Semana(p: Props & { dados: Folha }) {
  const { dados } = p;
  const ir = (dias: number) => p.aoMudar({ ...p.filtro, semana: somarDias(dados.semana, dias) });
  return (
    <>
      <div className="flex flex-wrap items-center gap-2 text-[13px]">
        <Button variante="contorno" className="h-8 px-3 text-xs" onClick={() => ir(-7)}>
          Semana anterior
        </Button>
        <span className="font-medium tabular-nums">{rotuloDaSemana(dados.dias)}</span>
        <Button variante="contorno" className="h-8 px-3 text-xs" onClick={() => ir(7)}>
          Próxima semana
        </Button>
        <span className="ml-auto text-texto-2 tabular-nums">
          {dados.usuario.nome}: {formatarDuracao(dados.totalSeg)} na semana, faturável{" "}
          {formatarDuracao(dados.totalFaturavelSeg)}
        </span>
        <Exportar usuarioId={p.filtro.usuarioId} semana={dados.semana} />
      </div>
      {dados.linhas.length === 0 ? (
        <EstadoVazio titulo="Nenhum tempo lançado nesta semana" />
      ) : (
        <div className="overflow-x-auto">
          <TabelaDaFolha folha={dados} aoAbrirTarefa={p.aoAbrirTarefa} />
        </div>
      )}
    </>
  );
}

function Exportar(filtro: { usuarioId?: string; semana: string }) {
  const exportar = useExportarFolha();
  return (
    <>
      <Button
        variante="contorno"
        className="h-8 px-3 text-xs"
        disabled={exportar.isPending}
        onClick={() =>
          exportar.mutate(filtro, { onSuccess: ({ arquivo, nome }) => baixar(arquivo, nome) })
        }
      >
        Exportar CSV
      </Button>
      <ErroPerto texto={mensagemDoErro(exportar.error)} />
    </>
  );
}
