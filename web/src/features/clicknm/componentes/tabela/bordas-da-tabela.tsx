import type { Campo } from "../../api/campos";
import type {
  ColunaVisualizacao,
  ConfigVisualizacao,
  DonoVisualizacao,
} from "../../api/visualizacoes";
import { rotuloDaColuna } from "../lista/celula";
import type { Calculo } from "./colunas-da-tabela";
import { RodapeDaColuna } from "./rodape-da-tabela";

interface Props {
  colunas: ColunaVisualizacao[];
  campos: ReadonlyMap<string, Campo>;
}

const COLUNA = "flex min-w-36 flex-1 items-center border-r px-2";

export function CabecalhoDaTabela({ colunas, campos }: Props) {
  return (
    <div
      role="row"
      className="flex w-max min-w-full border-b bg-card text-xs text-muted-foreground"
    >
      <span role="columnheader" className="flex h-8 w-12 items-center justify-end border-r px-2">
        #
      </span>
      <span role="columnheader" className="flex h-8 w-72 items-center border-r px-2">
        Tarefa
      </span>
      {colunas.map((c, i) => (
        <span key={i} role="columnheader" className={`h-8 ${COLUNA}`}>
          {rotuloDaColuna(c, campos)}
        </span>
      ))}
    </div>
  );
}

interface RodapeProps extends Props {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao;
  aoMudarCalculo: ((chave: string, calculo: Calculo | undefined) => void) | undefined;
}

export function RodapeDaTabela({ colunas, campos, ...p }: RodapeProps) {
  return (
    <div role="row" aria-label="Rodapé" className="flex w-max min-w-full bg-card">
      <span className="w-12 border-r" />
      <span className="w-72 border-r" />
      {colunas.map((c, i) => (
        <span key={i} className={`h-9 justify-end ${COLUNA}`}>
          <RodapeDaColuna {...p} coluna={c} rotulo={rotuloDaColuna(c, campos)} campos={campos} />
        </span>
      ))}
    </div>
  );
}
