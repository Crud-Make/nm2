import { useId, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { ID_DO_CLICKUP, useRaioXDaTarefa, type RaioXTarefa } from "../api/validacao-acervo";
import { Numero, TabelaDeProblemas, n } from "./problemas-do-acervo";

const ID_INVALIDO =
  "O ID da tarefa no ClickUp tem de 7 a 12 letras minúsculas ou números, sem espaço nem símbolo.";

// spec 091, prova no backend: o que o PostgreSQL guarda de uma tarefa, pelo tarefa_id exato
export function RaioXDaTarefa() {
  const conferir = useRaioXDaTarefa();
  return (
    <div className="space-y-3">
      <CampoDoId
        ocupado={conferir.isPending}
        aoConferir={(tarefa) => conferir.mutate(tarefa)}
        aoRecusar={() => conferir.reset()}
      />
      <Estado conferir={conferir} />
    </div>
  );
}

interface PropsDoCampo {
  ocupado: boolean;
  aoConferir: (tarefa: string) => void;
  aoRecusar: () => void;
}

// ID fora do padrão do contrato não vai à API: o aviso fica perto do campo e o resultado anterior sai
function CampoDoId(p: PropsDoCampo) {
  const [id, setId] = useState("");
  const [invalido, setInvalido] = useState(false);
  const idDoAviso = useId();
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const tarefa = id.trim();
    const valido = ID_DO_CLICKUP.test(tarefa);
    setInvalido(!valido);
    if (valido) p.aoConferir(tarefa);
    else p.aoRecusar();
  };
  return (
    <form onSubmit={enviar} className="max-w-xl space-y-1" noValidate>
      <div className="flex gap-2">
        <Input
          aria-label="ID da tarefa no ClickUp"
          placeholder="ID da tarefa no ClickUp"
          value={id}
          aria-invalid={invalido}
          aria-describedby={invalido ? idDoAviso : undefined}
          onChange={(e) => {
            setId(e.target.value);
            setInvalido(false);
          }}
        />
        <Button type="submit" disabled={p.ocupado || id.trim() === ""}>
          Conferir
        </Button>
      </div>
      {invalido && (
        <p id={idDoAviso} role="alert" className="text-sm text-destructive">
          {ID_INVALIDO}
        </p>
      )}
    </form>
  );
}

function Estado({ conferir }: { conferir: ReturnType<typeof useRaioXDaTarefa> }) {
  if (conferir.isPending)
    return (
      <p role="status" className="text-sm text-muted-foreground">
        Lendo os trechos da tarefa…
      </p>
    );
  if (conferir.isError)
    return (
      <p role="alert" className="text-sm text-atencao">
        {conferir.error.message}
      </p>
    );
  return conferir.data === undefined ? null : <Resultado r={conferir.data} />;
}

function Resultado({ r }: { r: RaioXTarefa }) {
  const vazio = r.trechos.length === 0 && r.mencoes.length === 0 && r.problemas.length === 0;
  return (
    <div className="space-y-5 text-sm">
      <Cabecalho r={r} />
      {vazio ? (
        <p>Nenhum trecho com este ID no acervo.</p>
      ) : (
        <>
          <Trechos trechos={r.trechos} />
          <Mencoes mencoes={r.mencoes} />
          <div className="space-y-1">
            <h4 className="font-medium">Problemas</h4>
            {r.problemas.length === 0 ? (
              <p className="text-muted-foreground">Nenhum problema nos trechos desta tarefa.</p>
            ) : (
              <TabelaDeProblemas lista={r.problemas} legenda="Problemas da tarefa" />
            )}
          </div>
        </>
      )}
    </div>
  );
}

function Cabecalho({ r }: { r: RaioXTarefa }) {
  return (
    <dl className="grid max-w-3xl gap-x-6 gap-y-2 sm:grid-cols-[auto_minmax(0,1fr)_auto]">
      <div>
        <dt className="text-muted-foreground">ID no ClickUp</dt>
        <dd className="font-mono text-base">{r.tarefa}</dd>
      </div>
      <div>
        <dt className="text-muted-foreground">Tarefa no NM</dt>
        <dd className="text-base">
          {r.tarefaNoNM === undefined ? (
            "Tarefa não importada do ClickUp"
          ) : (
            <>
              {r.tarefaNoNM.titulo}{" "}
              <a
                href={r.tarefaNoNM.link}
                className="text-sm text-[#0045d5] hover:underline dark:text-[#349dff]"
              >
                Abrir tarefa
              </a>
            </>
          )}
        </dd>
      </div>
      <Numero rotulo="Fontes" valor={r.fontes} />
    </dl>
  );
}

const COLUNAS_TRECHO = [
  "Fonte",
  "Parte",
  "Título",
  "Caracteres",
  "Primeira linha",
  "Última linha",
  "IDs citados",
] as const;

const NUMERICAS: ReadonlySet<string> = new Set(["Parte", "Caracteres"]);

function Trechos({ trechos }: { trechos: RaioXTarefa["trechos"] }) {
  if (trechos.length === 0) return <p>Nenhum trecho com este ID no acervo.</p>;
  return (
    <div className="max-h-96 overflow-auto">
      <table className="w-full text-sm">
        <caption className="sr-only">Trechos da tarefa</caption>
        <thead>
          <tr className="border-b text-left text-muted-foreground">
            {COLUNAS_TRECHO.map((c) => (
              <th
                key={c}
                className={`py-1 pr-4 font-medium ${NUMERICAS.has(c) ? "text-right" : ""}`}
              >
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {trechos.map((t) => (
            <tr key={`${t.fonteId}-${t.parte}`} className="border-b align-top last:border-0">
              <td className="py-1 pr-4">{t.fonte}</td>
              <td className="py-1 pr-4 text-right tabular-nums">{n(t.parte)}</td>
              <td className="py-1 pr-4">{t.titulo}</td>
              <td className="py-1 pr-4 text-right tabular-nums">{n(t.caracteres)}</td>
              <Linha texto={t.primeiraLinha} />
              <Linha texto={t.ultimaLinha} />
              <td className="py-1 font-mono text-xs">{t.idsCitados.join(", ") || "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Linha({ texto }: { texto: string }) {
  return (
    <td className="py-1 pr-4 text-muted-foreground">
      <span className="block max-w-64 truncate" title={texto}>
        {texto || "—"}
      </span>
    </td>
  );
}

function Mencoes({ mencoes }: { mencoes: RaioXTarefa["mencoes"] }) {
  return (
    <div className="space-y-1">
      <h4 className="font-medium">Citado em trechos de outras tarefas</h4>
      {mencoes.length === 0 ? (
        <p className="text-muted-foreground">Nenhum trecho de outra tarefa cita este ID.</p>
      ) : (
        <ul className="max-h-60 max-w-3xl divide-y overflow-y-auto border-y" aria-label="Menções">
          {mencoes.map((m, i) => (
            <li
              key={`${m.fonte}-${m.parte}-${i}`}
              className="grid gap-x-4 py-1.5 md:grid-cols-[minmax(0,1fr)_6rem_12rem]"
            >
              <span>{m.fonte}</span>
              <span className="tabular-nums">parte {n(m.parte)}</span>
              <span className="font-mono text-xs">
                {m.tarefa === undefined ? "trecho sem tarefa" : `tarefa ${m.tarefa}`}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
