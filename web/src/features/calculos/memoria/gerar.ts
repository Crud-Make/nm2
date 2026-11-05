import { baixar, nomeDoArquivo, type DadosDaMemoria, type Formato } from "./dados";
import { memoriaEmExcel } from "./excel";
import { memoriaEmPdf } from "./pdf";
import { memoriaEmWord } from "./word";

const GERADOR: Record<Formato, (d: DadosDaMemoria) => Promise<Blob>> = {
  pdf: memoriaEmPdf,
  xlsx: memoriaEmExcel,
  docx: memoriaEmWord,
};

export async function baixarMemoria(
  base: Omit<DadosDaMemoria, "geradoEm">,
  formato: Formato,
): Promise<void> {
  const d = { ...base, geradoEm: new Date() };
  baixar(await GERADOR[formato](d), nomeDoArquivo(d, formato));
}
