import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useEditarMaterial, type Material, type SituacaoEscolhida } from "../api/conhecimento";
import { mensagemDoErro } from "../formatacao";

const OPCOES = [
  ["automatica", "Automática"],
  ["oficial", "Oficial"],
  ["historica", "Histórica"],
  ["nao_validada", "Não validada"],
] as const satisfies readonly (readonly [SituacaoEscolhida, string])[];

const EXPLICACAO: Record<SituacaoEscolhida, string> = {
  automatica:
    "Oficial para FAQ, base CACO, canal do Claude e pasta TREINAMENTO CACO; o resto, não validada.",
  oficial:
    "Vai junto em toda pergunta da equipe que pode ver este material: não marque anexo de conversa nem documento de cliente.",
  historica: "O Caco ainda encontra, e avisa que já não vale.",
  nao_validada: "O Caco ainda encontra, e avisa que ninguém conferiu.",
};

interface Props {
  material: Material;
  aoFechar: () => void;
}

function useMudanca({ material, aoFechar }: Props) {
  const [situacao, setSituacao] = useState<SituacaoEscolhida>(
    material.situacaoMarcada ?? "automatica",
  );
  const [valeAte, setValeAte] = useState(material.valeAte ?? "");
  const editar = useEditarMaterial(material.id);
  const temData = situacao === "oficial" || situacao === "historica";
  const data = temData ? valeAte : "";
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    editar.mutate({ situacao, ...(data === "" ? {} : { valeAte: data }) }, { onSuccess: aoFechar });
  }
  const mudou =
    situacao !== (material.situacaoMarcada ?? "automatica") || data !== (material.valeAte ?? "");
  return { situacao, setSituacao, valeAte, setValeAte, temData, editar, mudou, salvar };
}

export function MudarSituacao(props: Props) {
  const { material, aoFechar } = props;
  const m = useMudanca(props);
  const id = `situacao-${material.id}`;
  return (
    <form
      onSubmit={m.salvar}
      aria-label={`Mudar situação de ${material.nome}`}
      className="mt-3 max-w-2xl space-y-3 border-l-2 border-border pl-3"
    >
      <div className="flex flex-wrap gap-3">
        <div className="space-y-1">
          <Label htmlFor={id}>Situação</Label>
          <select
            id={id}
            className="h-9 w-full rounded-md border border-input bg-card px-2 text-sm"
            value={m.situacao}
            aria-describedby={`${id}-explicacao`}
            onChange={(e) => {
              const escolhida = OPCOES.find(([v]) => v === e.target.value);
              if (escolhida) m.setSituacao(escolhida[0]);
            }}
          >
            {OPCOES.map(([valor, rotulo]) => (
              <option key={valor} value={valor}>
                {rotulo}
              </option>
            ))}
          </select>
        </div>
        {m.temData && (
          <div className="space-y-1">
            <Label htmlFor={`${id}-data`}>
              {m.situacao === "oficial" ? "Vale até (opcional)" : "Valeu até (opcional)"}
            </Label>
            <Input
              id={`${id}-data`}
              type="date"
              value={m.valeAte}
              onChange={(e) => m.setValeAte(e.target.value)}
            />
          </div>
        )}
      </div>
      <p id={`${id}-explicacao`} className="text-xs text-muted-foreground">
        {EXPLICACAO[m.situacao]}
      </p>
      {m.editar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(m.editar.error, "Não foi possível mudar a situação. Tente de novo.")}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!m.mudou || m.editar.isPending}>
          {m.editar.isPending ? "Salvando…" : "Salvar situação"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
