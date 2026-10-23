// Builds public/models/iss.glb for iOS WebGL from NASA's 96 MB IGOAL model (github.com/nasa/NASA-3D-Resources, "International Space Station (ISS) (D) (IGOAL)"), saved as models-src/iss-igoal.glb.
import { mkdir } from 'node:fs/promises';
import { NodeIO } from '@gltf-transform/core';
import { ALL_EXTENSIONS, KHRDracoMeshCompression } from '@gltf-transform/extensions';
import { dedup, meshopt, prune, simplify, textureCompress, weld } from '@gltf-transform/functions';
import draco3d from 'draco3dgltf';
import { MeshoptEncoder, MeshoptSimplifier } from 'meshoptimizer';
import sharp from 'sharp';

// detail meshes, handrails and external payloads go; every other node name must survive for picking and docking anchors
const DROP = /[_.]Details|Handrail|^Payload_/i;

await MeshoptEncoder.ready;
const io = new NodeIO()
  .registerExtensions(ALL_EXTENSIONS)
  .registerDependencies({
    'draco3d.decoder': await draco3d.createDecoderModule(),
    'meshopt.encoder': MeshoptEncoder,
  });

const doc = await io.read('models-src/iss-igoal.glb');
// decoded on read; dropping it stops the writer re-encoding Draco, which needs WASM decoder files in the app
doc.createExtension(KHRDracoMeshCompression).dispose();

const dropped = new Set();
for (const node of doc.getRoot().listNodes()) {
  if (DROP.test(node.getName())) node.traverse((n) => dropped.add(n));
}
dropped.forEach((node) => node.dispose());

await doc.transform(
  prune(),
  dedup(),
  weld(),
  simplify({ simplifier: MeshoptSimplifier, ratio: 0.5, error: 0.001 }),
  textureCompress({ encoder: sharp, targetFormat: 'webp', slots: /^baseColor/, resize: [512, 512] }),
  textureCompress({ encoder: sharp, targetFormat: 'webp', slots: /^(normal|metallicRoughness|occlusion|emissive)/, resize: [256, 256] }),
  prune(),
  meshopt({ encoder: MeshoptEncoder, level: 'medium' }),
);

await mkdir('public/models', { recursive: true });
await io.write('public/models/iss.glb', doc);
console.log(`dropped ${dropped.size} nodes; kept ${doc.getRoot().listNodes().length}`);
