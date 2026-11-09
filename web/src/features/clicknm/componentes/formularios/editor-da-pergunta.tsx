import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { CampoEmVigor } from "../../api/campos";
import type { Pergunta } from "../../api/formularios";
import { ErroPerto } from "../erro-perto";
import { comTipo, ehEscolha, ROTULO_DO_TIPO, TIPOS } from "./modelo";
import { PAGINAS, paginaDe } from "./paginas";
import { Destino, MostrarSe, Opcoes, Varias } from "./partes-da-pergunta";

interface Props {
  pergunta: Pergunta;
  indice: number;
  perguntas: readonly Pergunta[];
  campos: readonly CampoEmVigor[];
  erro: string | undefined;
  aoMudar: (p: Pergunta) => void;
  aoMover: (passo: -1 | 1) => void;
  aoTirar: () => void;
}

const SELETOR = "h-9 rounded-lg border border-input bg-card px-2 text-sm";

export function EditorDaPergunta(p: Props) {
  const { pergunta, aoMudar } = p;
  const numero = p.indice + 1;
  return (
    <li
      aria-label={`Pergunta ${numero}`}
      aria-invalid={p.erro !== undefined}
      className="flex flex-col gap-2 rounded-lg border px-3 py-3 aria-invalid:border-destructive"
    >
      <Topo {...p} numero={numero} />
      <Input
        aria-label={`Título da pergunta ${numero}`}
        value={pergunta.titulo}
        maxLength={200}
        onChange={(e) => aoMudar({ ...pergunta, titulo: e.target.value })}
      />
      <Input
        aria-label={`Ajuda da pergunta ${numero}`}
        placeholder={pergunta.tipo === "informacao" ? "Texto do bloco" : "Ajuda (opcional)"}
        value={pergunta.ajuda ?? ""}
        maxLength={500}
        onChange={(e) =>
          aoMudar({ ...pergunta, ajuda: e.target.value === "" ? undefined : e.target.value })
        }
      />
      {ehEscolha(pergunta.tipo) && <Opcoes pergunta={pergunta} aoMudar={aoMudar} />}
      {pergunta.tipo === "pessoas" && (
        <Varias pergunta={pergunta} campos={p.campos} aoMudar={aoMudar} />
      )}
      {pergunta.tipo !== "informacao" && <Configuracoes {...p} />}
      <ErroPerto texto={p.erro} />
    </li>
  );
}

function Topo(p: Props & { numero: number }) {
  const { pergunta } = p;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-[13px] text-muted-foreground tabular-nums">{p.numero}.</span>
      <select
        aria-label={`Tipo da pergunta ${p.numero}`}
        className={SELETOR}
        value={pergunta.tipo}
        onChange={(e) => {
          const tipo = TIPOS.find((t) => t === e.target.value);
          if (tipo !== undefined) p.aoMudar(comTipo(pergunta, tipo));
        }}
      >
        {TIPOS.map((t) => (
          <option key={t} value={t}>
            {ROTULO_DO_TIPO[t]}
          </option>
        ))}
      </select>
      <select
        aria-label={`Página da pergunta ${p.numero}`}
        className={SELETOR}
        value={paginaDe(pergunta)}
        onChange={(e) => p.aoMudar({ ...pergunta, pagina: Number(e.target.value) })}
      >
        {PAGINAS.map((n) => (
          <option key={n} value={n}>
            Página {n + 1}
          </option>
        ))}
      </select>
      <span className="flex-1" />
      <Mover {...p} />
      <Button variante="fantasma" className="h-8 px-2 text-destructive" onClick={p.aoTirar}>
        Tirar pergunta {p.numero}
      </Button>
    </div>
  );
}

function Mover(p: Props) {
  return (
    <>
      <Button
        variante="fantasma"
        className="h-8 px-2"
        disabled={p.indice === 0}
        onClick={() => p.aoMover(-1)}
      >
        Subir
      </Button>
      <Button
        variante="fantasma"
        className="h-8 px-2"
        disabled={p.indice === p.perguntas.length - 1}
        onClick={() => p.aoMover(1)}
      >
        Descer
      </Button>
    </>
  );
}

// obrigatória, destino e mostrarSe (o bloco de informação não tem resposta)
function Configuracoes(p: Props) {
  const { pergunta, aoMudar } = p;
  const vaiParaNome = pergunta.destino === "nome";
  return (
    <div className="flex flex-wrap items-end gap-3">
      <label className="flex h-9 items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={pergunta.obrigatoria}
          disabled={vaiParaNome}
          onChange={(e) => aoMudar({ ...pergunta, obrigatoria: e.target.checked })}
        />
        Obrigatória{vaiParaNome && " (o nome da tarefa sempre é)"}
      </label>
      <Destino pergunta={pergunta} perguntas={p.perguntas} campos={p.campos} aoMudar={aoMudar} />
      <MostrarSe pergunta={pergunta} indice={p.indice} perguntas={p.perguntas} aoMudar={aoMudar} />
    </div>
  );
}
