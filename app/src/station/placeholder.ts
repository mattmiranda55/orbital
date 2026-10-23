import * as THREE from 'three';
import { station } from '@/data';

// Primitive stand-in for the NASA IGOAL glTF: same node names, so picking and the info cards carry over.

const X = new THREE.Vector3(1, 0, 0), Y = new THREE.Vector3(0, 1, 0), Z = new THREE.Vector3(0, 0, 1);
const negX = X.clone().negate(), negY = Y.clone().negate();

const mat = (color: number) => new THREE.MeshStandardMaterial({ color, roughness: 0.65, metalness: 0.15 });

function cone(len: number, r: number, rTop: number, axis: THREE.Vector3, color: number) {
  const m = new THREE.Mesh(new THREE.CylinderGeometry(rTop, r, len, 28), mat(color));
  m.quaternion.setFromUnitVectors(Y, axis);
  return m;
}
const cyl = (len: number, r: number, axis: THREE.Vector3, color: number) => cone(len, r, r, axis, color);
const at = (m: THREE.Object3D, x: number, y: number, z: number) => (m.position.set(x, y, z), m);

function part(key: string, ...meshes: THREE.Object3D[]) {
  const g = new THREE.Group();
  g.userData = { kind: 'module', key };
  g.add(...meshes);
  return g;
}

// LL2 docking_location name -> where a vehicle sits and which module owns the port; the IGOAL model will use its IDA / PMA nodes here
const ports = new Map(Object.entries({
  'Harmony forward': { pos: new THREE.Vector3(13.6, 0, 0), dir: X, module: 'Node2' },
  'Harmony zenith': { pos: new THREE.Vector3(10, 2.2, 0), dir: Y, module: 'Node2' },
  'Harmony nadir': { pos: new THREE.Vector3(10, -2.2, 0), dir: negY, module: 'Node2' },
  'Unity nadir': { pos: new THREE.Vector3(-4, -2.3, 0), dir: negY, module: 'Node1' },
  'Zvezda aft': { pos: new THREE.Vector3(-31.5, 0, 0), dir: negX, module: 'Zvezda_SM' },
  'Poisk zenith': { pos: new THREE.Vector3(-20.5, 5.9, 0), dir: Y, module: 'MRM2' },
  'Rassvet nadir': { pos: new THREE.Vector3(-12, -7.6, 0), dir: negY, module: 'MRM1' },
  'Prichal nadir': { pos: new THREE.Vector3(-20.5, -18.3, 0), dir: negY, module: 'Prichal' },
}));

export function portAnchor(name: string) {
  const port = ports.get(name);
  if (!port) throw new Error(`No 3D anchor for docking port "${name}"`);
  return port;
}

// built along +Y, then pointed out of the port
function vehicle(family: string) {
  const g = new THREE.Group();
  if (family === 'dragon') {
    g.add(at(cone(3.2, 2.0, 1.0, Y, 0xf2f2f2), 0, 1.6, 0));
    g.add(at(cyl(2.8, 2.0, Y, 0x2a2f36), 0, 4.6, 0));
  } else if (family === 'cygnus') {
    g.add(at(cyl(6, 1.5, Y, 0xc9a96a), 0, 3, 0));
    for (const s of [1, -1]) g.add(at(new THREE.Mesh(new THREE.CylinderGeometry(3, 3, 0.15, 24).rotateX(Math.PI / 2), mat(0x2c2b30)), s * 4.6, 5, 0));
  } else {
    const shell = family === 'soyuz' ? 0x8c9a72 : 0x9aa184;
    g.add(at(new THREE.Mesh(new THREE.SphereGeometry(1.1, 20, 14), mat(shell)), 0, 1.1, 0));
    g.add(at(cone(1.8, 1.2, 0.9, Y, shell), 0, 3.0, 0));
    g.add(at(cyl(2.6, 1.4, Y, 0xd9d9d0), 0, 5.2, 0));
    for (const s of [1, -1]) g.add(at(new THREE.Mesh(new THREE.BoxGeometry(4, 1.2, 0.1), mat(0x2c2b30)), s * 3.4, 5.2, 0));
  }
  return g;
}

export function buildStation() {
  const root = new THREE.Group();
  const US = 0xdfe3e8, RU = 0xcfd3c4, JP = 0xe6e2d8, EU = 0xe1e4ea;

  root.add(
    part('Node2', at(cyl(7, 2.2, X, US), 10, 0, 0)),
    part('USLab', at(cyl(8.5, 2.2, X, US), 2.5, 0, 0)),
    part('Node1', at(cyl(5, 2.3, X, US), -4, 0, 0)),
    part('Zarya_FGB', at(cyl(12, 2.0, X, RU), -12.5, 0, 0)),
    part('Zvezda_SM', at(cyl(9, 2.1, X, RU), -27, 0, 0), at(cone(4, 1.4, 2.1, X, RU), -20.5, 0, 0)),
    part('Columbus', at(cyl(7, 2.2, Z, EU), 10, 0, 5.8)),
    part('JEM_PM', at(cyl(11, 2.2, Z, JP), 10, 0, -8.7)),
    part('JEM_PS', at(cyl(4, 2.0, Y, JP), 10, 4.2, -8.2)),
    part('JEM_EF', at(new THREE.Mesh(new THREE.BoxGeometry(5, 1.2, 5.5), mat(0xb9bdc4)), 10, 0, -17)),
    part('Node3', at(cyl(7, 2.2, Z, US), -4, 0, -6.2)),
    part('Cupola', at(new THREE.Mesh(new THREE.SphereGeometry(1.5, 24, 12, 0, Math.PI * 2, Math.PI / 2, Math.PI / 2), mat(0xc8ccd2)), -4, -2.1, -6.6)),
    part('PMM', at(cyl(6.5, 2.2, X, EU), 1.5, 0, -6.6)),
    part('BEAM', at(new THREE.Mesh(new THREE.CapsuleGeometry(1.5, 1.6, 8, 20).rotateZ(Math.PI / 2), mat(0xf0ece2)), -8.6, 0, -6.6)),
    part('Bishop_Airlock', at(cone(2.2, 1.2, 0.9, Z, US), -4, 0, -10.8)),
    part('Airlock', at(cyl(4.5, 1.9, Z, US), -4, 0, 4.6)),
    part('MRM2', at(cyl(4, 1.3, Y, RU), -20.5, 3.9, 0)),
    part('MRM1', at(cyl(6, 1.2, Y, RU), -12, -4.6, 0)),
    part('MLM', at(cyl(13, 2.1, Y, RU), -20.5, -8.4, 0)),
    part('Prichal', at(new THREE.Mesh(new THREE.SphereGeometry(1.7, 24, 16), mat(RU)), -20.5, -16.6, 0)),
  );

  // truss + radiators are one tap target, arrays another
  const truss = at(new THREE.Mesh(new THREE.BoxGeometry(2.4, 2.4, 100), new THREE.MeshStandardMaterial({ color: 0x9aa3ad, roughness: 0.8, metalness: 0.15 })), 2.5, 4.4, 0);
  const radiators = [-15, 15].map((z) => at(new THREE.Mesh(new THREE.BoxGeometry(5, 0.15, 12), mat(0xf4f4f2)), 2.5, 7, z));
  root.add(part('Truss', truss, ...radiators));
  const wings = [];
  for (const z of [-46, -36, 36, 46]) for (const s of [1, -1]) {
    // the real arrays read copper-brown
    wings.push(at(new THREE.Mesh(new THREE.BoxGeometry(10, 32, 0.2), new THREE.MeshStandardMaterial({ color: 0x7a5230, roughness: 0.45, metalness: 0.4 })), 2.5, 4.4 + s * 17.5, z));
  }
  root.add(part('Arrays', ...wings));

  return root;
}

// userData.key is the index into station.docked
export function buildVehicles() {
  const root = new THREE.Group();
  station.value.docked.forEach((d, i) => {
    const p = portAnchor(d.port);
    const v = vehicle(d.family);
    v.quaternion.setFromUnitVectors(Y, p.dir);
    v.position.copy(p.pos);
    v.userData = { kind: 'vehicle', key: i };
    root.add(v);
  });
  return root;
}
