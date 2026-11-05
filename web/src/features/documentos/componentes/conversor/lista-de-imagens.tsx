import { BotaoAdicionar, Numero, Seta } from "../escaner/miniaturas-do-scanner";
import type { Conversor, Imagem } from "./use-conversor";

// Ordem e remoção das imagens (NM ONE ConversorDocumentos.tsx:346-380).
export function ListaDeImagens({
  conversor,
  aoAdicionar,
}: {
  conversor: Conversor;
  aoAdicionar: () => void;
}) {
  return (
    <div className="grid grid-cols-3 gap-2.5 sm:grid-cols-4 lg:grid-cols-5">
      {conversor.imagens.map((img, i) => (
        <ItemDaImagem key={img.url} conversor={conversor} imagem={img} indice={i} />
      ))}
      <BotaoAdicionar rotulo="Mais imagens" aoClicar={aoAdicionar} />
    </div>
  );
}

function ItemDaImagem({
  conversor,
  imagem,
  indice,
}: {
  conversor: Conversor;
  imagem: Imagem;
  indice: number;
}) {
  const ultima = indice === conversor.imagens.length - 1;
  return (
    <div className="relative">
      <div className="aspect-[3/4] overflow-hidden rounded-lg bg-muted ring-1 ring-border">
        <img src={imagem.url} alt={imagem.arquivo.name} className="h-full w-full object-cover" />
      </div>
      <Numero valor={indice + 1} />
      <div className="absolute top-1 right-1 flex gap-0.5">
        <Seta
          rotulo="Mover para antes"
          desligada={indice === 0}
          aoClicar={() => conversor.mover(indice, -1)}
        >
          ‹
        </Seta>
        <Seta
          rotulo="Mover para depois"
          desligada={ultima}
          aoClicar={() => conversor.mover(indice, 1)}
        >
          ›
        </Seta>
        <Seta rotulo="Tirar imagem" desligada={false} aoClicar={() => conversor.tirar(indice)}>
          ×
        </Seta>
      </div>
    </div>
  );
}
