import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { ErroDoTempo } from "../../api/tempo";
import type { Membro } from "../../api/tipos";
import { lerTags } from "../../tempo";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

export interface DadosDoTempo {
  duracao: string;
  notas: string;
  tags: string[];
  faturavel: boolean;
  usuarioId?: string;
}

interface Props {
  inicial?: Omit<DadosDoTempo, "usuarioId">;
  // só para gestor e admin, no lançamento novo: lançar por outra pessoa da equipe
  pessoas?: Membro[];
  euId?: string;
  pendente: boolean;
  erro: Error | null;
  rotulo: string;
  aoEnviar: (dados: DadosDoTempo) => void;
  aoCancelar?: () => void;
}

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";

// o 422 com detail "duracao" fica embaixo do campo da duração; o resto, embaixo do formulário
function errosDe(erro: Error | null) {
  if (erro instanceof ErroDoTempo && erro.campo === "duracao") {
    return { duracao: erro.titulo ?? "Duração não entendida. Use 1h 15m, 90m ou 1,5h." };
  }
  return { geral: mensagemDoErro(erro) };
}

function useCampos(p: Props) {
  const [duracao, setDuracao] = useState(p.inicial?.duracao ?? "");
  const [notas, setNotas] = useState(p.inicial?.notas ?? "");
  const [tags, setTags] = useState(p.inicial?.tags.join(", ") ?? "");
  const [faturavel, setFaturavel] = useState(p.inicial?.faturavel ?? false);
  const [usuarioId, setUsuarioId] = useState(p.euId ?? "");
  const lidas = lerTags(tags);
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (duracao.trim() === "" || lidas.erro !== undefined) return;
    const outra = usuarioId !== "" && usuarioId !== p.euId ? { usuarioId } : {};
    const dados = { duracao: duracao.trim(), notas: notas.trim(), tags: lidas.tags, faturavel };
    p.aoEnviar({ ...dados, ...outra });
  };
  return {
    valores: { duracao, notas, tags, faturavel, usuarioId },
    mudar: { setDuracao, setNotas, setTags, setFaturavel, setUsuarioId },
    erroDasTags: lidas.erro,
    enviar,
  };
}

type Campos = ReturnType<typeof useCampos>;

export function FormularioDeTempo(p: Props) {
  const campos = useCampos(p);
  const erros = errosDe(p.erro);
  const { valores } = campos;
  return (
    <form onSubmit={campos.enviar} className="flex flex-col gap-2 text-[13px]">
      <LinhaDaDuracao {...p} campos={campos} invalida={erros.duracao !== undefined} />
      <p className="text-xs text-muted-foreground">
        Ex.: 1h 15m, 90m, 1,5h; número sozinho são minutos.
        {p.inicial === undefined && " Termina agora."}
      </p>
      <ErroPerto texto={erros.duracao} />
      <NotaETags campos={campos} />
      <ErroPerto texto={campos.erroDasTags ?? erros.geral} />
      <div className="flex gap-2">
        <Button
          type="submit"
          className="h-8 px-3 text-xs"
          disabled={p.pendente || valores.duracao.trim() === ""}
        >
          {p.rotulo}
        </Button>
        {p.aoCancelar !== undefined && (
          <Button variante="fantasma" className="h-8 px-3 text-xs" onClick={p.aoCancelar}>
            Cancelar
          </Button>
        )}
      </div>
    </form>
  );
}

function NotaETags({ campos }: { campos: Campos }) {
  const { valores, mudar } = campos;
  return (
    <>
      <textarea
        aria-label="Nota do lançamento"
        value={valores.notas}
        onChange={(e) => mudar.setNotas(e.target.value)}
        maxLength={1000}
        rows={2}
        placeholder="Nota (opcional)"
        className="rounded-md border border-input bg-card px-2 py-1.5"
      />
      <input
        aria-label="Tags do lançamento"
        value={valores.tags}
        onChange={(e) => mudar.setTags(e.target.value)}
        placeholder="Tags separadas por vírgula"
        className={CAMPO}
      />
    </>
  );
}

function LinhaDaDuracao(p: Props & { campos: Campos; invalida: boolean }) {
  const { valores, mudar } = p.campos;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <input
        aria-label="Duração"
        value={valores.duracao}
        onChange={(e) => mudar.setDuracao(e.target.value)}
        placeholder="1h 15m"
        maxLength={40}
        aria-invalid={p.invalida}
        className={`${CAMPO} w-28`}
      />
      {p.pessoas !== undefined && (
        <select
          aria-label="Lançar por"
          value={valores.usuarioId}
          onChange={(e) => mudar.setUsuarioId(e.target.value)}
          className={`${CAMPO} min-w-0 flex-1`}
        >
          {p.pessoas.map((x) => (
            <option key={x.id} value={x.id}>
              {x.id === p.euId ? `${x.nome} (eu)` : x.nome}
            </option>
          ))}
        </select>
      )}
      <label className="flex items-center gap-1.5 text-texto-2">
        <input
          type="checkbox"
          checked={valores.faturavel}
          onChange={(e) => mudar.setFaturavel(e.target.checked)}
        />
        Faturável
      </label>
    </div>
  );
}
