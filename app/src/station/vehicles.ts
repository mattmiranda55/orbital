import * as THREE from 'three';
import { station } from '@/data';
import { AFT, FORWARD, NADIR, ZENITH } from './model';

export const vehicleFamilies = new Map(Object.entries({
  dragon: 'SpaceX capsule. Crew Dragon flies astronauts; Cargo Dragon brings supplies up and experiments back to Earth.',
  soyuz: "Russian crew ferry; stays docked as the crew's lifeboat.",
  progress: 'Uncrewed Russian cargo ship; also reboosts the station.',
  cygnus: 'Uncrewed cargo ship, grappled by Canadarm2 and berthed.',
}));

// LL2 docking_location name -> model node whose outer face (along dir) the vehicle sits on, and the module card that lists it
const ports = new Map(Object.entries({
  'Harmony forward': { node: 'IDA2', dir: FORWARD, module: 'Node2' },
  'Harmony zenith': { node: 'IDA3', dir: ZENITH, module: 'Node2' },
  'Harmony nadir': { node: 'Node2', dir: NADIR, module: 'Node2' },
  'Unity nadir': { node: 'Node1', dir: NADIR, module: 'Node1' },
  'Zvezda aft': { node: 'Zvezda_SM', dir: AFT, module: 'Zvezda_SM' },
  'Poisk zenith': { node: 'MRM2', dir: ZENITH, module: 'MRM2' },
  'Rassvet nadir': { node: 'MRM1', dir: NADIR, module: 'MRM1' },
  'Prichal nadir': { node: 'Russian_RSNode_DockingModule', dir: NADIR, module: 'Russian_RSNode_DockingModule' },
}));

export function port(name: string) {
  const found = ports.get(name);
  if (!found) throw new Error(`No 3D anchor for docking port "${name}"`);
  return found;
}

// centre of the node's bounding-box face that points along dir
function anchor(model: THREE.Object3D, name: string) {
  const { node, dir } = port(name);
  const target = model.getObjectByName(node);
  if (!target) throw new Error(`Station model has no node "${node}" for port "${name}"`);
  const box = new THREE.Box3().setFromObject(target);
  const pos = box.getCenter(new THREE.Vector3());
  if (dir.x) pos.x = dir.x > 0 ? box.max.x : box.min.x;
  if (dir.y) pos.y = dir.y > 0 ? box.max.y : box.min.y;
  return { pos, dir };
}

const Y = new THREE.Vector3(0, 1, 0);
const mat = (color: number) => new THREE.MeshStandardMaterial({ color, roughness: 0.65, metalness: 0.15 });
const cone = (len: number, r: number, rTop: number, color: number) => new THREE.Mesh(new THREE.CylinderGeometry(rTop, r, len, 28), mat(color));
const at = (m: THREE.Object3D, x: number, y: number, z: number) => (m.position.set(x, y, z), m);

// primitive stand-ins in metres until vehicle models exist; built along +Y, then pointed out of the port
function vehicle(family: string) {
  const g = new THREE.Group();
  if (family === 'dragon') {
    g.add(at(cone(3.2, 2.0, 1.0, 0xf2f2f2), 0, 1.6, 0));
    g.add(at(cone(2.8, 2.0, 2.0, 0x2a2f36), 0, 4.6, 0));
  } else if (family === 'cygnus') {
    g.add(at(cone(6, 1.5, 1.5, 0xc9a96a), 0, 3, 0));
    for (const s of [1, -1]) g.add(at(new THREE.Mesh(new THREE.CylinderGeometry(3, 3, 0.15, 24).rotateX(Math.PI / 2), mat(0x2c2b30)), s * 4.6, 5, 0));
  } else {
    const shell = family === 'soyuz' ? 0x8c9a72 : 0x9aa184;
    g.add(at(new THREE.Mesh(new THREE.SphereGeometry(1.1, 20, 14), mat(shell)), 0, 1.1, 0));
    g.add(at(cone(1.8, 1.2, 0.9, shell), 0, 3.0, 0));
    g.add(at(cone(2.6, 1.4, 1.4, 0xd9d9d0), 0, 5.2, 0));
    for (const s of [1, -1]) g.add(at(new THREE.Mesh(new THREE.BoxGeometry(4, 1.2, 0.1), mat(0x2c2b30)), s * 3.4, 5.2, 0));
  }
  return g;
}

// every mesh carries { kind: 'vehicle', key } with key = index into station.docked
export function buildVehicles(model: THREE.Object3D) {
  const root = new THREE.Group();
  station.value.docked.forEach((d, i) => {
    const { pos, dir } = anchor(model, d.port);
    const v = vehicle(d.family);
    v.quaternion.setFromUnitVectors(Y, dir);
    v.position.copy(pos);
    v.traverse((o) => { o.userData = { kind: 'vehicle', key: i }; });
    root.add(v);
  });
  return root;
}
