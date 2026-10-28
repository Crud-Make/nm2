import { useState } from "react";

import { ehStatus, ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useDefinirMateriais,
  useMateriaisDisponiveis,
  useMateriaisDoAtendimento,
  type MaterialDoAgente,
} from "../api/materiais";

// spec 022: quais materiais da tela Conhecimento o agente de Atendimento consulta
export function MateriaisDoAtendimento({ admin }: { admin: boolean }) {
  const materiais = useMateriaisDisponiveis();
  const escolha = useMateriaisDoAtendimento();
  return (
    <section aria-labelledby="materiais-do-atendimento" className="space-y-3">
      <div className="space-y-1">
        <h2 id="materiais-do-atendimento" className="text-base font-semibold">
          Materiais que o Atendimento consulta
        </h2>
        <p className="text-sm text-muted-foreground">
          Sem material escolhido, o agente responde só pelas instruções.
        </p>
      </div>
      {materiais.isPending || escolha.isPending ? (
        <Carregando rotulo="Lendo os materiais do agente">
          <Esqueleto className="h-20 w-full" />
        </Carregando>
      ) : materiais.isError || escolha.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler os materiais do agente."
          aoTentar={() => void Promise.all([materiais.refetch(), escolha.refetch()])}
        />
      ) : materiais.data.length === 0 ? (
        <p className="text-sm">Nenhum material na tela Conhecimento ainda.</p>
      ) : (
        <Escolha
          key={escolha.data.join()}
          materiais={materiais.data}
          salvos={escolha.data}
          admin={admin}
        />
      )}
    </section>
  );
}

interface PropsDaEscolha {
  materiais: MaterialDoAgente[];
  salvos: string[];
  admin: boolean;
}

function useEscolha(salvos: string[]) {
  const [marcados, setMarcados] = useState(() => new Set(salvos));
  const definir = useDefinirMateriais();
  const mudou = marcados.size !== salvos.length || salvos.some((id) => !marcados.has(id));
  function alternar(id: string) {
    const novo = new Set(marcados);
    if (!novo.delete(id)) novo.add(id);
    setMarcados(novo);
  }
  return { marcados, definir, mudou, alternar };
}

function Escolha({ materiais, salvos, admin }: PropsDaEscolha) {
  const { marcados, definir, mudou, alternar } = useEscolha(salvos);
  return (
    <div className="space-y-3">
      <ul className="divide-y border-y">
        {materiais.map((m) => (
          <li key={m.id} className="flex items-center gap-3 py-2">
            <input
              id={`material-${m.id}`}
              type="checkbox"
              disabled={!admin}
              checked={marcados.has(m.id)}
              onChange={() => alternar(m.id)}
            />
            <label htmlFor={`material-${m.id}`} className="min-w-0 flex-1 truncate text-sm">
              {m.nome}
            </label>
            {m.estado !== "pronta" && (
              <span className="text-xs text-muted-foreground">ainda não está pronto</span>
            )}
          </li>
        ))}
      </ul>
      {definir.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(definir.error)}
        </p>
      )}
      {admin && (
        <Button
          disabled={!mudou || definir.isPending}
          onClick={() => definir.mutate([...marcados])}
        >
          {definir.isPending ? "Salvando…" : "Salvar materiais"}
        </Button>
      )}
    </div>
  );
}

function mensagemDoErro(erro: Error): string {
  if (ehStatus(erro, 403)) return "Só um admin escolhe os materiais.";
  if (erro instanceof ErroDaApi && erro.status === 422) {
    return erro.titulo ?? "Um dos materiais foi arquivado. Recarregue e escolha de novo.";
  }
  return "Não foi possível salvar. Tente de novo.";
}
