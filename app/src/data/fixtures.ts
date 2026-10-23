// Shaped like the trimmed LL2 / SNAPI responses, so these double as the backend's response contract.

const now = Date.now();
const h = (hours: number) => new Date(now + hours * 3600e3).toISOString();

export const providers = {
  spacex: { id: 121, name: "SpaceX", abbrev: "SpX" },
  blueOrigin: { id: 141, name: "Blue Origin", abbrev: "BO" },
  rocketLab: { id: 147, name: "Rocket Lab", abbrev: "RL" },
  ula: { id: 124, name: "United Launch Alliance", abbrev: "ULA" },
  northrop: { id: 257, name: "Northrop Grumman", abbrev: "NG" },
  firefly: { id: 265, name: "Firefly Aerospace", abbrev: "FF" },
};

const status = {
  go: { abbrev: "Go", name: "Go for launch", key: "go" },
  tbc: { abbrev: "TBC", name: "To be confirmed", key: "tbc" },
  tbd: { abbrev: "TBD", name: "To be determined", key: "tbd" },
  hold: { abbrev: "Hold", name: "On hold", key: "hold" },
};

const pads = {
  slc4e: { name: "Space Launch Complex 4E", location: "Vandenberg SFB, California", tz: "America/Los_Angeles", lat: 34.632, lon: -120.611 },
  lc39a: { name: "Launch Complex 39A", location: "Kennedy Space Center, Florida", tz: "America/New_York", lat: 28.608, lon: -80.604 },
  slc40: { name: "Space Launch Complex 40", location: "Cape Canaveral SFS, Florida", tz: "America/New_York", lat: 28.562, lon: -80.577 },
  slc41: { name: "Space Launch Complex 41", location: "Cape Canaveral SFS, Florida", tz: "America/New_York", lat: 28.583, lon: -80.583 },
  lc36: { name: "Launch Complex 36", location: "Cape Canaveral SFS, Florida", tz: "America/New_York", lat: 28.471, lon: -80.538 },
  lc1b: { name: "Rocket Lab LC-1B", location: "Māhia Peninsula, New Zealand", tz: "Pacific/Auckland", lat: -39.262, lon: 177.865 },
  slc2w: { name: "Space Launch Complex 2W", location: "Vandenberg SFB, California", tz: "America/Los_Angeles", lat: 34.756, lon: -120.622 },
  starbase: { name: "Orbital Launch Pad A", location: "Starbase, Texas", tz: "America/Chicago", lat: 25.997, lon: -97.157 },
};

const falcon9 = {
  full_name: "Falcon 9 Block 5",
  description: "Two-stage rocket with a reusable first stage that lands on a droneship or back at the launch site.",
  length: 70, diameter: 3.65, leo_capacity: 22800, gto_capacity: 8300, launch_cost: 52000000,
  successful_launches: 639, failed_launches: 1, successful_landings: 625, attempted_landings: 630,
};

const starlinkTimeline = [
  ["-PT38M", "Go for propellant load", "Launch director verifies go for propellant load"],
  ["-PT35M", "RP-1 loading", "First stage fuel loading begins"],
  ["-PT35M", "Stage 1 LOX load", "First stage liquid oxygen loading begins"],
  ["-PT16M", "Stage 2 LOX load", "Second stage liquid oxygen loading begins"],
  ["-PT7M", "Engine chill", "Merlin engines chill before ignition"],
  ["-PT1M", "Flight computer checks", "Final checks; tanks to flight pressure"],
  ["-PT45S", "Go for launch", "Launch director gives the final go"],
  ["PT0S", "Liftoff", ""],
  ["PT1M12S", "Max Q", "Peak aerodynamic pressure"],
  ["PT2M27S", "MECO", "First stage main engines cut off"],
  ["PT2M31S", "Stage separation", ""],
  ["PT2M38S", "Second stage ignition", ""],
  ["PT8M35S", "SECO", "Second stage engine cut off"],
  ["PT8M50S", "Booster landing", "First stage lands on the droneship"],
  ["PT1H1M", "Satellite deployment", "27 Starlink satellites released"],
].map(([relative_time, abbrev, description]) => ({ relative_time, type: { abbrev, description } }));

export const launches = [
  { id: "e2886a96", name: "Starlink Group 15-16", provider: providers.spacex, rocket: "Falcon 9 Block 5",
    status: status.go,
    net: h(9.52), net_precision: "Minute",
    window_start: h(9.52), window_end: h(13.52),
    pad: pads.slc4e,
    mission: {
      type: "Communications",
      orbit: { name: "Low Earth Orbit", abbrev: "LEO" },
      description: "A batch of 27 satellites for SpaceX's Starlink internet constellation, launched into a polar-ish orbit from California.",
    },
    configuration: falcon9,
    booster: {
      serial_number: "B1082", launcher_flight_number: 26, reused: true,
      turn_around_time: "22 days 11 hours", previous_flight: "Starlink Group 17-4",
      landing: { attempt: true, location: "Of Course I Still Love You", abbrev: "OCISLY", type: "ASDS", downrange_distance: 574, description: "B1082 will land on the droneship OCISLY after its 26th flight." },
    },
    probability: 95, weather_concerns: "None expected. Light winds at the pad.",
    vid_urls: [{ title: "Starlink mission", publisher: "SpaceX", source: "x.com", url: "https://x.com/i/broadcasts/1mGPaZgYgLDJN", start_time: h(9.35), live: false }],
    info_urls: [{ title: "Mission page", source: "spacex.com", url: "https://www.spacex.com/launches/sl-15-16" }],
    flightclub_url: "https://flightclub.io/result?llId=e2886a96-5ce9-4f45-872f-4e25a00be837",
    timeline: starlinkTimeline,
    updates: [
      { comment: "Booster and droneship assignment confirmed.", created_on: h(-20) },
      { comment: "Launch window moved 10 minutes earlier.", created_on: h(-46) },
      { comment: "Added launch.", created_on: h(-210) },
    ],
    stats: { agency_launch_attempt_count_year: 124, pad_launch_attempt_count: 306, pad_turnaround: "3 days 7 hours" },
  },
  { id: "a17c03d2", name: "The Lightning Strikes Twice", provider: providers.rocketLab, rocket: "Electron",
    status: status.tbc, net: h(38.2), net_precision: "Hour", pad: pads.lc1b,
    mission: { type: "Earth science", orbit: { name: "Sun-Synchronous Orbit", abbrev: "SSO" }, description: "A small radar-imaging satellite for a commercial Earth-observation customer." },
  },
  { id: "5c0b9e44", name: "USSF-112", provider: providers.ula, rocket: "Vulcan VC4S",
    status: status.go, net: h(77.5), net_precision: "Minute", pad: pads.slc41,
    mission: { type: "Government/Top secret", orbit: { name: "Geostationary Orbit", abbrev: "GEO" }, description: "A US Space Force national security mission flown direct to geostationary orbit." },
  },
  { id: "9d2f61aa", name: "Blue Moon Pathfinder", provider: providers.blueOrigin, rocket: "New Glenn",
    status: status.hold, net: h(81), net_precision: "Day", pad: pads.lc36,
    mission: { type: "Lunar exploration", orbit: { name: "Trans-lunar injection", abbrev: "TLI" }, description: "Uncrewed demonstration of the Blue Moon lander. Held after a ground-system issue during the wet dress rehearsal." },
  },
  { id: "c41e07b8", name: "CRS-35", provider: providers.spacex, rocket: "Falcon 9 Block 5",
    status: status.go, net: h(141.7), net_precision: "Minute", pad: pads.lc39a,
    mission: { type: "Resupply", orbit: { name: "Low Earth Orbit", abbrev: "LEO" }, description: "Cargo Dragon carries science, supplies and hardware to the ISS and docks at Harmony zenith." },
  },
  { id: "7ab3c912", name: "Getting Fired Up", provider: providers.firefly, rocket: "Firefly Alpha",
    status: status.tbd, net: h(220), net_precision: "Day", pad: pads.slc2w,
    mission: { type: "Technology demo", orbit: { name: "Low Earth Orbit", abbrev: "LEO" }, description: "Rideshare of small technology-demonstration satellites." },
  },
  { id: "1f9e2c07", name: "Cygnus NG-25", provider: providers.spacex, rocket: "Falcon 9 Block 5",
    status: status.tbc, net: h(290), net_precision: "Hour", pad: pads.slc40,
    mission: { type: "Resupply", orbit: { name: "Low Earth Orbit", abbrev: "LEO" }, description: "Northrop Grumman's Cygnus cargo ship, launched on Falcon 9 and berthed to Unity by Canadarm2." },
  },
  { id: "4e8d1b55", name: "Flight 13", provider: providers.spacex, rocket: "Starship",
    status: status.tbd, net: h(504), net_precision: "Month", pad: pads.starbase,
    mission: { type: "Test flight", orbit: { name: "Suborbital", abbrev: "Sub" }, description: "Integrated flight test of Starship and Super Heavy." },
  },
];

// tone: how much accent tints the placeholder image
export const news = [
  { id: 40535, title: "Crew-12 hands the station over to Crew-13 as cargo Dragon arrives", news_site: "NASASpaceflight", tone: "28%", published_at: h(-1.2), featured: true, summary: "Four new crew members settled in aboard the station this week while a cargo Dragon brought fresh science.", launches: [] },
  { id: 40531, title: "Falcon 9 set for Vandenberg Starlink launch overnight", news_site: "Spaceflight Now", tone: "12%", published_at: h(-3.5), featured: false, summary: "Booster B1082 is set to fly for the 26th time and land on the droneship in the Pacific.", launches: ["e2886a96"] },
  { id: 40528, title: "New Glenn lander mission on hold after rehearsal issue", news_site: "SpaceNews", tone: "6%", published_at: h(-6), featured: false, summary: "Blue Origin says a ground-system fault during fueling needs to be fixed before a new date is set.", launches: ["9d2f61aa"] },
  { id: 40522, title: "Spacewalk planned to swap a failed station camera", news_site: "NASA", tone: "34%", published_at: h(-9), featured: false, summary: "Two astronauts will exit the Quest airlock next week.", launches: [] },
  { id: 40517, title: "Vulcan rolls out for its next national security launch", news_site: "Spaceflight Now", tone: "12%", published_at: h(-14), featured: false, summary: "ULA's rocket moves to the pad ahead of USSF-112.", launches: ["5c0b9e44"] },
  { id: 40509, title: "Europe's next cargo vehicle passes design review", news_site: "ESA", tone: "18%", published_at: h(-22), featured: false, summary: "The vehicle is on track for a first flight later this decade.", launches: [] },
  { id: 40501, title: "Starlink passes another subscriber milestone", news_site: "Teslarati", tone: "2%", published_at: h(-30), featured: false, summary: "SpaceX's satellite internet service keeps growing.", launches: ["e2886a96"] },
];

export const iss = {
  expedition: { id: 168, name: "Expedition 75" },
  onboard_crew: 7,
  orbit: { inclination: 51.64, period_min: 92.9, altitude_km: 418, speed_kmh: 27580 },
  docked: [
    { port: "Harmony forward", node: "IDA2", vehicle: "Crew Dragon Grace", family: "dragon", flight: "Crew-13", docked: h(-70), crew: [
      { name: "Ava Lindqvist", role: "Spacecraft commander", agency: "NASA", tone: "30%" },
      { name: "Marcus Bell", role: "Pilot", agency: "NASA", tone: "8%" },
      { name: "Noor Haddad", role: "Mission specialist", agency: "CSA", tone: "22%" },
      { name: "Ilya Petrenko", role: "Mission specialist", agency: "Roscosmos", tone: "14%" },
    ] },
    { port: "Harmony zenith", node: "IDA3", vehicle: "Cargo Dragon", family: "dragon", flight: "CRS-34", docked: h(-30), crew: [] },
    { port: "Prichal nadir", node: "Prichal", vehicle: "Soyuz MS-29", family: "soyuz", flight: "Soyuz MS-29", docked: h(-1100), crew: [
      { name: "Sergei Volkov", role: "Commander", agency: "Roscosmos", tone: "26%" },
      { name: "Dina Orlova", role: "Flight engineer", agency: "Roscosmos", tone: "4%" },
      { name: "Priya Raman", role: "Flight engineer", agency: "NASA", tone: "18%" },
    ] },
    { port: "Zvezda aft", node: "Zvezda_SM", vehicle: "Progress MS-33", family: "progress", flight: "Progress MS-33", docked: h(-2000), crew: [] },
    { port: "Poisk zenith", node: "MRM2", vehicle: "Progress MS-34", family: "progress", flight: "Progress MS-34", docked: h(-400), crew: [] },
    { port: "Unity nadir", node: "Node1", vehicle: "Cygnus NG-24", family: "cygnus", flight: "NG-24", docked: h(-900), crew: [] },
  ],
};

// Prichal / Truss / Arrays are placeholder keys: the IGOAL model uses Russian_RSNode_DockingModule, Truss_*, IROSA_*
export const modules = new Map(Object.entries({
  Zarya_FGB: { name: "Zarya", agency: "Russia (built), US (funded)", year: 1998, blurb: "The first module launched. Today it's mostly storage and propellant tanks." },
  Zvezda_SM: { name: "Zvezda", agency: "Roscosmos", year: 2000, blurb: "Core of the Russian segment: life support, crew quarters, and the aft port Progress ships use to reboost the station." },
  Node1: { name: "Unity", agency: "NASA", year: 1998, blurb: "The first US node. It joins the US and Russian segments." },
  USLab: { name: "Destiny", agency: "NASA", year: 2001, blurb: "The main US laboratory. Many of the station's science racks live here." },
  Airlock: { name: "Quest", agency: "NASA", year: 2001, blurb: "The airlock for US spacewalks." },
  Node2: { name: "Harmony", agency: "NASA", year: 2007, blurb: "A hub linking Destiny, Columbus and Kibo. Crew and cargo Dragons dock at its forward and zenith ports." },
  Node3: { name: "Tranquility", agency: "NASA", year: 2010, blurb: "Life support, the toilet and exercise gear. The Cupola, BEAM and Leonardo attach here." },
  Cupola: { name: "Cupola", agency: "ESA", year: 2010, blurb: "Seven-window observation dome, also used as a workstation for the robotic arm." },
  Columbus: { name: "Columbus", agency: "ESA", year: 2008, blurb: "Europe's laboratory module." },
  JEM_PM: { name: "Kibo", agency: "JAXA", year: 2008, blurb: "Japan's laboratory, the largest single module on the station." },
  JEM_PS: { name: "Kibo logistics module", agency: "JAXA", year: 2008, blurb: "Storage section mounted on top of Kibo." },
  JEM_EF: { name: "Kibo exposed facility", agency: "JAXA", year: 2009, blurb: "An outdoor porch for experiments that need direct exposure to space." },
  PMM: { name: "Leonardo", agency: "ESA / ASI", year: 2011, blurb: "Permanent storage module." },
  BEAM: { name: "BEAM", agency: "NASA / Bigelow", year: 2016, blurb: "An inflatable test module, now used for storage." },
  Bishop_Airlock: { name: "Bishop", agency: "Commercial", year: 2020, blurb: "Commercial airlock used to release small satellites and throw out trash." },
  MRM2: { name: "Poisk", agency: "Roscosmos", year: 2009, blurb: "Russian spacewalk airlock with a docking port on top." },
  MRM1: { name: "Rassvet", agency: "Roscosmos", year: 2010, blurb: "Russian docking port and storage." },
  MLM: { name: "Nauka", agency: "Roscosmos", year: 2021, blurb: "Russian multipurpose laboratory, home of the European Robotic Arm." },
  Prichal: { name: "Prichal", agency: "Roscosmos", year: 2021, blurb: "A ball-shaped Russian node with five free docking ports." },
  Truss: { name: "Integrated truss", agency: "NASA", year: 2000, blurb: "The 109 m backbone carrying solar arrays, radiators and the robotic arm's rail." },
  Arrays: { name: "Solar arrays", agency: "NASA", year: 2000, blurb: "Eight original wings, now partly shaded by newer roll-out iROSA arrays." },
}));

export const vehicleFamilies = new Map(Object.entries({
  dragon: "SpaceX capsule. Crew Dragon flies astronauts; Cargo Dragon brings supplies up and experiments back to Earth.",
  soyuz: "Russian crew ferry; stays docked as the crew's lifeboat.",
  progress: "Uncrewed Russian cargo ship; also reboosts the station.",
  cygnus: "Uncrewed cargo ship, grappled by Canadarm2 and berthed.",
}));
