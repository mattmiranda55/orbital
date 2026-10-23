import * as THREE from 'three';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { MeshoptDecoder } from 'three/addons/libs/meshopt_decoder.module.js';
import modulesJson from './modules.json';

export const modules = new Map(Object.entries(modulesJson));

// station frame once loaded: forward (velocity) is -X, zenith is +Y, the truss runs along Z
export const FORWARD = new THREE.Vector3(-1, 0, 0);
export const AFT = new THREE.Vector3(1, 0, 0);
export const ZENITH = new THREE.Vector3(0, 1, 0);
export const NADIR = new THREE.Vector3(0, -1, 0);

const TRUSS_LENGTH_M = 109;

// tap targets that span several model nodes
const ARRAYS = /IROSA|_Array|BETA_ROT/;
const GROUPS = [
  { pattern: /^(Truss_|Z1$|MT_Location$|PORT_ALPHA_ROT$|STBD_ALPHA_ROT$)/, key: 'Truss' },
  { pattern: /^(ELC_|ESP)\d/, key: 'Carriers' },
  { pattern: /^(PMA|IDA)\d/, key: 'Adapters' },
  { pattern: /^SSRMS_/, key: 'Canadarm2' },
  { pattern: /^SPDM_/, key: 'Dextre' },
];

// arrays first (they hang off the alpha joints), then a group, else the module's own root-child node name
function moduleKey(mesh: THREE.Object3D, root: THREE.Object3D) {
  let top = mesh;
  for (let o = mesh; o !== root; o = o.parent!) {
    if (ARRAYS.test(o.name)) return 'Arrays';
    top = o;
  }
  const group = GROUPS.find((g) => g.pattern.test(top.name));
  if (group) return group.key;
  return top.name;
}

export async function loadStationModel() {
  const loader = new GLTFLoader().setMeshoptDecoder(MeshoptDecoder);
  const gltf = await loader.loadAsync('/models/iss.glb');
  const root = gltf.scene.getObjectByName('SSREF_IGOAL')!;

  // the export's (-s,-s,-s) root scale mirrors the station (Columbus ends up to port); un-mirroring z leaves a plain 180° turn
  root.scale.z *= -1;

  const size = new THREE.Box3().setFromObject(gltf.scene).getSize(new THREE.Vector3());
  gltf.scene.scale.setScalar(TRUSS_LENGTH_M / size.z);
  const centre = new THREE.Box3().setFromObject(gltf.scene).getCenter(new THREE.Vector3());
  gltf.scene.position.sub(centre);
  gltf.scene.updateMatrixWorld(true);

  const missing = new Set();
  gltf.scene.traverse((o) => {
    if (!(o instanceof THREE.Mesh)) return;
    const key = moduleKey(o, root);
    if (!modules.has(key)) missing.add(key);
    o.userData = { kind: 'module', key };
    // materials are shared across modules; highlight needs its own copy per mesh
    if (o.material instanceof THREE.MeshStandardMaterial) o.material = o.material.clone();
  });
  if (missing.size) throw new Error(`modules.json has no entry for: ${[...missing].join(', ')}`);

  return gltf.scene;
}
