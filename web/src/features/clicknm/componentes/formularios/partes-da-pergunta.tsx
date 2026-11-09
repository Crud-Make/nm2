import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { CampoEmVigor } from "../../api/campos";
import type { Pergunta } from "../../api/formularios";
import { comDestino, destinosPossiveis, escolhasAntes, sem } from "./modelo";

const SELETOR = "h-9 rounded-lg border border-input bg-card px-2 text-sm";

interface ParteProps {
  pergunta: Pergunta;
  aoMudar: (p: Pergunta) => void;
}

interface SeletorProps {
  rotulo: string;
  valor: string;
  vazio?: string;
  opcoes: readonly { valor: string; rotulo: string }[];
  aoMudar: (valor: string) => void;
}

function Seletor({ rotulo, valor, vazio, opcoes, aoMudar }: SeletorProps) {
  return (
    <label className="flex flex-col gap-1 text-[13px]">
      {rotulo}
      <select className={SELETOR} value={valor} onChange={(e) => aoMudar(e.target.value)}>
        {vazio !== undefined && <option value="">{vazio}</option>}
        {opcoes.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
    </label>
  );
}

interface LinhaProps {
  numero: number;
  valor: string;
  travada: boolean;
  aoMudar: (valor: string) => void;
  aoTirar: (() => void) | undefined;
}

function LinhaDaOpcao({ numero, valor, travada, aoMudar, aoTirar }: LinhaProps) {
  return (
    <div className="flex items-center gap-2">
      <Input
        aria-label={`Opção ${numero}`}
        className="h-9"
        value={valor}
        maxLength={200}
        disabled={travada}
        onChange={(e) => aoMudar(e.target.value)}
      />
      {aoTirar !== undefined && (
        <Button variante="fantasma" className="h-8 px-2" onClick={aoTirar}>
          Tirar opção {numero}
        </Button>
      )}
    </div>
  );
}

// a escolha que vai para prioridade ou para um campo usa as opções do destino, sem editar
export function Opcoes({ pergunta, aoMudar }: ParteProps) {
  const opcoes = pergunta.opcoes ?? [];
  const travadas = pergunta.destino !== undefined && pergunta.destino !== "descricao";
  const trocar = (novas: string[]) => aoMudar({ ...pergunta, opcoes: novas });
  return (
    <fieldset className="flex flex-col gap-1 pl-4">
      <legend className="text-[13px] text-muted-foreground">
        Opções{travadas && " (vêm do destino escolhido)"}
      </legend>
      {opcoes.map((o, i) => (
        <LinhaDaOpcao
          // a posição é a identidade da opção enquanto o texto muda
          key={i}
          numero={i + 1}
          valor={o}
          travada={travadas}
          aoMudar={(v) => trocar(opcoes.map((x, j) => (j === i ? v : x)))}
          aoTirar={
            travadas || opcoes.length < 2
              ? undefined
              : () => trocar(opcoes.filter((_, j) => j !== i))
          }
        />
      ))}
      {!travadas && opcoes.length < 50 && (
        <Button
          variante="fantasma"
          className="h-8 self-start px-2"
          onClick={() => trocar([...opcoes, `Opção ${opcoes.length + 1}`])}
        >
          Acrescentar opção
        </Button>
      )}
    </fieldset>
  );
}

interface DestinoProps extends ParteProps {
  perguntas: readonly Pergunta[];
  campos: readonly CampoEmVigor[];
}

// só uma pergunta vai para o nome da tarefa
export function Destino({ pergunta, perguntas, campos, aoMudar }: DestinoProps) {
  const nomeOcupado = perguntas.some((x) => x.id !== pergunta.id && x.destino === "nome");
  const possiveis = destinosPossiveis(pergunta, campos).filter(
    (d) => d.valor !== "nome" || !nomeOcupado,
  );
  return (
    <Seletor
      rotulo="Vai para"
      valor={pergunta.destino ?? ""}
      vazio="Só a descrição"
      opcoes={possiveis}
      aoMudar={(v) => aoMudar(comDestino(pergunta, v || undefined, campos))}
    />
  );
}

interface MostrarSeProps extends ParteProps {
  indice: number;
  perguntas: readonly Pergunta[];
}

// mostrar esta pergunta só quando uma escolha anterior tiver a opção marcada
export function MostrarSe({ pergunta, indice, perguntas, aoMudar }: MostrarSeProps) {
  const anteriores = escolhasAntes(perguntas, indice);
  if (anteriores.length === 0) return null;
  const regra = pergunta.mostrarSe;
  const alvo = anteriores.find((x) => x.id === regra?.perguntaId);
  const escolherPergunta = (id: string) => {
    const nova = anteriores.find((x) => x.id === id);
    const igual = nova?.opcoes?.[0];
    if (nova === undefined || igual === undefined) return aoMudar(sem(pergunta, "mostrarSe"));
    aoMudar({ ...pergunta, mostrarSe: { perguntaId: nova.id, igual } });
  };
  return (
    <div className="flex flex-wrap items-end gap-2">
      <Seletor
        rotulo="Mostrar só se"
        valor={regra?.perguntaId ?? ""}
        vazio="Sempre mostrar"
        opcoes={anteriores.map((x) => ({ valor: x.id, rotulo: x.titulo }))}
        aoMudar={escolherPergunta}
      />
      {regra !== undefined && alvo !== undefined && (
        <Seletor
          rotulo="for igual a"
          valor={regra.igual}
          opcoes={(alvo.opcoes ?? []).map((o) => ({ valor: o, rotulo: o }))}
          aoMudar={(igual) => aoMudar({ ...pergunta, mostrarSe: { ...regra, igual } })}
        />
      )}
    </div>
  );
}

interface VariasProps extends ParteProps {
  campos: readonly CampoEmVigor[];
}

// quem responde escolhe uma pessoa da equipe ou várias; o destino que não aceita várias sai
export function Varias({ pergunta, campos, aoMudar }: VariasProps) {
  const trocar = (varias: boolean) => {
    const nova = varias ? { ...pergunta, varias } : sem(pergunta, "varias");
    const cabe = destinosPossiveis(nova, campos).some((d) => d.valor === pergunta.destino);
    aoMudar(pergunta.destino === undefined || cabe ? nova : sem(nova, "destino"));
  };
  return (
    <label className="flex items-center gap-2 pl-4 text-sm">
      <input
        type="checkbox"
        checked={pergunta.varias === true}
        onChange={(e) => trocar(e.target.checked)}
      />
      Permitir escolher várias pessoas
    </label>
  );
}
