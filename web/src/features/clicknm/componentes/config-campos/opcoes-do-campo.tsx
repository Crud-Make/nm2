import type { OpcaoCampo } from "../../api/campos";

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";
const COR_PADRAO = "#6b7280";
const LIMITE = 200;

interface Props {
  opcoes: readonly OpcaoCampo[];
  // campo já gravado: tirar a opção limpa o valor das tarefas que a usavam
  gravado: boolean;
  aoMudar: (opcoes: OpcaoCampo[]) => void;
}

function mover<T>(itens: readonly T[], de: number, para: number): T[] {
  const novo = [...itens];
  const [item] = novo.splice(de, 1);
  if (item !== undefined) novo.splice(para, 0, item);
  return novo;
}

export function OpcoesDoCampo({ opcoes, gravado, aoMudar }: Props) {
  const mudar = (i: number, parte: Partial<OpcaoCampo>) =>
    aoMudar(opcoes.map((o, j) => (j === i ? { ...o, ...parte } : o)));
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-[13px] font-medium">Opções</legend>
      {opcoes.length === 0 && (
        <p className="text-[13px] text-muted-foreground">Nenhuma opção ainda.</p>
      )}
      <ol className="flex flex-col gap-1">
        {opcoes.map((o, i) => (
          <LinhaDaOpcao
            // a opção nova ainda não tem id: a posição a identifica até gravar
            key={o.id ?? `nova-${i}`}
            opcao={o}
            posicao={i}
            total={opcoes.length}
            aoMudar={(parte) => mudar(i, parte)}
            aoMover={(para) => aoMudar(mover(opcoes, i, para))}
            aoTirar={() => aoMudar(opcoes.filter((_, j) => j !== i))}
          />
        ))}
      </ol>
      {opcoes.length < LIMITE && (
        <button
          type="button"
          className="self-start text-xs text-muted-foreground hover:text-foreground"
          onClick={() => aoMudar([...opcoes, { nome: "", cor: COR_PADRAO }])}
        >
          + Adicionar opção
        </button>
      )}
      {gravado && (
        <p className="text-xs text-atencao">
          Tirar uma opção limpa o valor das tarefas que a usam, ao gravar.
        </p>
      )}
    </fieldset>
  );
}

interface LinhaProps {
  opcao: OpcaoCampo;
  posicao: number;
  total: number;
  aoMudar: (parte: Partial<OpcaoCampo>) => void;
  aoMover: (para: number) => void;
  aoTirar: () => void;
}

function LinhaDaOpcao({ opcao, posicao, total, aoMudar, aoMover, aoTirar }: LinhaProps) {
  const nome = opcao.nome === "" ? `opção ${posicao + 1}` : opcao.nome;
  return (
    <li className="flex items-center gap-2">
      <input
        type="color"
        aria-label={`Cor de ${nome}`}
        value={opcao.cor}
        onChange={(e) => aoMudar({ cor: e.target.value })}
        className="h-8 w-8 shrink-0 cursor-pointer rounded-md border border-input bg-card"
      />
      <input
        aria-label={`Nome da opção ${posicao + 1}`}
        value={opcao.nome}
        maxLength={60}
        onChange={(e) => aoMudar({ nome: e.target.value })}
        className={`${CAMPO} min-w-0 flex-1`}
      />
      <span className="flex gap-1 text-xs text-muted-foreground">
        <AcaoDaOpcao
          rotulo={`Subir ${nome}`}
          texto="Subir"
          desligado={posicao === 0}
          aoClicar={() => aoMover(posicao - 1)}
        />
        <AcaoDaOpcao
          rotulo={`Descer ${nome}`}
          texto="Descer"
          desligado={posicao === total - 1}
          aoClicar={() => aoMover(posicao + 1)}
        />
        <AcaoDaOpcao rotulo={`Tirar ${nome}`} texto="Tirar" desligado={false} aoClicar={aoTirar} />
      </span>
    </li>
  );
}

function AcaoDaOpcao(p: {
  rotulo: string;
  texto: string;
  desligado: boolean;
  aoClicar: () => void;
}) {
  return (
    <button
      type="button"
      aria-label={p.rotulo}
      disabled={p.desligado}
      onClick={p.aoClicar}
      className="hover:text-foreground disabled:opacity-40"
    >
      {p.texto}
    </button>
  );
}
