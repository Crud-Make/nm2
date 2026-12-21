import type { CampoDoCalculo } from "../../api/planilha";
import type { Peca } from "./agrupar";
import { CampoLista } from "./lista-do-calculo";
import { PenaEmLinha } from "./pena-do-formulario";
import { POR_TIPO } from "./por-tipo";
import type { Erros, Valor, Valores } from "./valores";

type Props = {
  campo: CampoDoCalculo;
  valor: Valor;
  erros: Erros;
  aoMudar: (v: Valor) => void;
};

export function CampoDoFormulario({ campo, valor, erros, aoMudar }: Props) {
  if (campo.tipo === "lista") {
    return <CampoLista campo={campo} valor={valor} erros={erros} aoMudar={aoMudar} />;
  }
  const Componente = POR_TIPO[campo.tipo];
  return (
    <Componente
      campo={campo}
      id={`calculo-${campo.chave}`}
      valor={Array.isArray(valor) ? "" : valor}
      erro={erros[campo.chave]}
      aoMudar={aoMudar}
    />
  );
}

type PropsDaPeca = {
  peca: Peca;
  valores: Valores;
  erros: Erros;
  aoMudar: (chave: string, v: Valor) => void;
};

// um campo do grupo, ou a pena em anos, meses e dias numa linha
export function PecaDoFormulario({ peca, valores, erros, aoMudar }: PropsDaPeca) {
  if (peca.tipo === "pena") {
    return (
      <PenaEmLinha
        campos={peca.campos}
        idDe={(chave) => `calculo-${chave}`}
        valorDe={(chave) => {
          const v = valores[chave];
          return v === undefined || Array.isArray(v) ? "" : v;
        }}
        erroDe={(chave) => erros[chave]}
        aoMudar={aoMudar}
      />
    );
  }
  const c = peca.campo;
  return (
    <CampoDoFormulario
      campo={c}
      valor={valores[c.chave] ?? ""}
      erros={erros}
      aoMudar={(v) => aoMudar(c.chave, v)}
    />
  );
}
