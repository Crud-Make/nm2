import { useId, useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useIniciarProducao, type Prioridade } from "../api/agenda";
import { useBaremaDaPasta } from "../api/barema";
import { useEquipe } from "../api/clientes";
import type { Pasta } from "../api/pasta";

const PRIORIDADES: Record<Prioridade, string> = {
  baixa: "Baixa",
  media: "Média",
  alta: "Alta",
  urgente: "Urgente",
};
const LISTA_DE_PRIORIDADES = Object.keys(PRIORIDADES) as Prioridade[];

// cartão "Iniciar Produção Jurídica": travado até o barema chegar a 100% (spec 071, item 15)
export function IniciarProducao({ pasta }: { pasta: Pasta }) {
  const barema = useBaremaDaPasta(pasta.id);
  const [aberto, setAberto] = useState(false);
  const [feito, setFeito] = useState(false);
  const completo =
    barema.data !== undefined &&
    barema.data.total > 0 &&
    barema.data.percentual === 100;
  return (
    <section
      aria-label="Iniciar Produção Jurídica"
      className="space-y-2 rounded-md border p-4"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <h2 className="text-sm font-semibold">Iniciar Produção Jurídica</h2>
          <p className="text-xs text-muted-foreground">
            {barema.isPending
              ? "Conferindo a documentação…"
              : barema.isError
                ? "Não foi possível conferir a documentação."
                : completo
                  ? "Documentação completa: crie a tarefa da produção para o responsável."
                  : `Liberado quando a documentação chegar a 100% (agora ${barema.data.percentual ?? 0}%).`}
          </p>
        </div>
        <Button disabled={!completo} onClick={() => setAberto(true)}>
          Iniciar Produção Jurídica
        </Button>
      </div>
      {feito && (
        <p
          role="status"
          className="text-xs text-emerald-600 dark:text-emerald-400"
        >
          Produção Jurídica iniciada: tarefa criada para o responsável.
        </p>
      )}
      {aberto && (
        <JanelaDeInicio
          pasta={pasta}
          aoFechar={() => setAberto(false)}
          aoCriar={() => {
            setAberto(false);
            setFeito(true);
          }}
        />
      )}
    </section>
  );
}

function Campo({
  rotulo,
  children,
}: {
  rotulo: string;
  children: (id: string) => ReactNode;
}) {
  const id = useId();
  return (
    <div className="space-y-1">
      <Label htmlFor={id} className="text-xs text-muted-foreground">
        {rotulo}
      </Label>
      {children(id)}
    </div>
  );
}

const SELETOR =
  "block h-9 w-full rounded-lg border border-input bg-card px-2 text-sm";

function useFormulario(pasta: Pasta, aoCriar: () => void) {
  const iniciar = useIniciarProducao(pasta.id);
  const [chave] = useState(() => crypto.randomUUID());
  const [tipo, setTipo] = useState(pasta.titulo ?? "");
  const [responsavelId, setResponsavelId] = useState(pasta.advogado?.id ?? "");
  const [prioridade, setPrioridade] = useState<Prioridade>("media");
  const [prazo, setPrazo] = useState("");
  const [observacoes, setObservacoes] = useState("");
  const [aviso, setAviso] = useState<string>();
  const enviar = () => {
    if (tipo.trim() === "") return setAviso("Informe o tipo da demanda");
    // mesma descrição do NM ONE (IniciarProducaoModal.tsx:39-40)
    const descricao =
      `Produção Jurídica — ${tipo.trim()} (${pasta.nome})` +
      (observacoes.trim() === "" ? "" : `\n${observacoes.trim()}`);
    iniciar.mutate(
      {
        chave,
        tarefa: {
          descricao,
          prioridade,
          responsavelId: responsavelId === "" ? undefined : responsavelId,
          prazo:
            prazo === ""
              ? undefined
              : new Date(`${prazo}T12:00:00-03:00`).toISOString(),
        },
      },
      {
        onSuccess: aoCriar,
        onError: () =>
          setAviso("Não foi possível criar a tarefa. Tente de novo."),
      },
    );
  };
  const campos = {
    tipo,
    setTipo,
    responsavelId,
    setResponsavelId,
    prioridade,
    setPrioridade,
  };
  return {
    ...campos,
    prazo,
    setPrazo,
    observacoes,
    setObservacoes,
    aviso,
    enviar,
    pendente: iniciar.isPending,
  };
}

export function JanelaDeInicio({
  pasta,
  aoFechar,
  aoCriar,
}: {
  pasta: Pasta;
  aoFechar: () => void;
  aoCriar: () => void;
}) {
  const f = useFormulario(pasta, aoCriar);
  const equipe = useEquipe();
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-iniciar-producao"
        onKeyDown={(e) => e.key === "Escape" && aoFechar()}
        className="w-full max-w-lg space-y-3 rounded-xl border bg-card p-5 shadow-lg"
      >
        <h2 id="titulo-iniciar-producao" className="font-semibold">
          Iniciar Produção Jurídica — {pasta.nome}
        </h2>
        <Campo rotulo="Tipo da demanda">
          {(id) => (
            <Input
              id={id}
              autoFocus
              value={f.tipo}
              onChange={(e) => f.setTipo(e.target.value)}
            />
          )}
        </Campo>
        <div className="grid gap-3 sm:grid-cols-3">
          <Campo rotulo="Responsável">
            {(id) => (
              <select
                id={id}
                value={f.responsavelId}
                onChange={(e) => f.setResponsavelId(e.target.value)}
                className={SELETOR}
              >
                <option value="">Sem responsável</option>
                {(equipe.data ?? []).map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.nome}
                  </option>
                ))}
              </select>
            )}
          </Campo>
          <Campo rotulo="Prioridade">
            {(id) => (
              <select
                id={id}
                value={f.prioridade}
                onChange={(e) => {
                  const p = LISTA_DE_PRIORIDADES.find(
                    (x) => x === e.target.value,
                  );
                  if (p !== undefined) f.setPrioridade(p);
                }}
                className={SELETOR}
              >
                {LISTA_DE_PRIORIDADES.map((p) => (
                  <option key={p} value={p}>
                    {PRIORIDADES[p]}
                  </option>
                ))}
              </select>
            )}
          </Campo>
          <Campo rotulo="Prazo interno">
            {(id) => (
              <Input
                id={id}
                type="date"
                value={f.prazo}
                onChange={(e) => f.setPrazo(e.target.value)}
              />
            )}
          </Campo>
        </div>
        <Campo rotulo="Observações">
          {(id) => (
            <textarea
              id={id}
              rows={3}
              value={f.observacoes}
              onChange={(e) => f.setObservacoes(e.target.value)}
              className="block w-full rounded-lg border border-input bg-card px-2 py-1.5 text-sm"
            />
          )}
        </Campo>
        {f.aviso !== undefined && (
          <p role="alert" className="text-sm text-destructive">
            {f.aviso}
          </p>
        )}
        <div className="flex justify-end gap-2 pt-2">
          <Button variante="contorno" onClick={aoFechar}>
            Cancelar
          </Button>
          <Button disabled={f.pendente} onClick={f.enviar}>
            Criar tarefa da produção
          </Button>
        </div>
      </div>
    </div>
  );
}
