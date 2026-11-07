import type { Campo } from "../../../api/campos";
import type { ConfigVisualizacao } from "../../../api/visualizacoes";
import { EditorDeColunas } from "./colunas";

type Tamanho = NonNullable<NonNullable<ConfigVisualizacao["cartao"]>["tamanho"]>;

const TAMANHOS: readonly (readonly [Tamanho, string])[] = [
  ["pequeno", "Pequeno"],
  ["medio", "Médio"],
  ["grande", "Grande"],
];

interface Props {
  config: ConfigVisualizacao;
  campos: readonly Campo[];
  aoMudar: (c: ConfigVisualizacao) => void;
}

// o que o cartão do Quadro mostra; quem desenha o cartão é o Quadro
export function EditorDoCartao({ config, campos, aoMudar }: Props) {
  const cartao = config.cartao ?? {};
  const mudar = (parte: Partial<typeof cartao>) =>
    aoMudar({ ...config, cartao: { ...cartao, ...parte } });
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-1 text-texto-2">
        Tamanho
        <select
          className="h-8 rounded-md border border-input bg-card px-2 text-[13px] text-foreground"
          value={cartao.tamanho ?? "medio"}
          onChange={(e) => mudar({ tamanho: TAMANHOS.find(([t]) => t === e.target.value)?.[0] })}
        >
          {TAMANHOS.map(([t, nome]) => (
            <option key={t} value={t}>
              {nome}
            </option>
          ))}
        </select>
      </label>
      <label className="flex items-center gap-2">
        <input
          type="checkbox"
          checked={cartao.recolherVazias ?? false}
          onChange={(e) => mudar({ recolherVazias: e.target.checked })}
        />
        Recolher colunas vazias
      </label>
      <p className="text-texto-2">Campos no cartão</p>
      <EditorDeColunas
        colunas={cartao.campos ?? []}
        campos={campos}
        maximo={8}
        comLargura={false}
        aoMudar={(c) => mudar({ campos: c })}
      />
    </div>
  );
}
