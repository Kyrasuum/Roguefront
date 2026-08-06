package input

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"roguefront/pkg/config"

	ui "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	json5 "github.com/zyedidia/json5"
)

var (
	Bindings map[string]map[string]string = make(map[string]map[string]string)

	prevControls map[string]map[string]bool = make(map[string]map[string]bool)
)

type Binding struct {
	Keys      map[string]bool
	Pressed   bool
	OnPress   *func()
	OnRelease *func()
}

// initialize bindings
func InitBindings() error {
	for scope, binding := range DefaultBindings {
		Bindings[scope] = binding
	}
	DetectControllers()

	return LoadConfigBindings()
}

// load config bindings from file
func LoadConfigBindings() error {
	filename := filepath.Join(config.ConfigDir, "bindings.json")
	createBindingsIfNotExist(filename)

	var parsed map[string]map[string]interface{}
	if _, e := os.Stat(filename); e == nil {
		input, err := ioutil.ReadFile(filename)
		if err != nil {
			return err
		}

		err = json5.Unmarshal(input, &parsed)
		if err != nil {
			return err
		}
	}

	for scope, binding := range parsed {
		for k, v := range binding {
			switch val := v.(type) {
			case string:
				bindKey(scope, k, val)
			default:
				return fmt.Errorf("Error reading bindings.json: non-string and non-map entry: %+v", k)
			}
		}
	}

	return nil
}

// attempt to create bindings file
func createBindingsIfNotExist(filename string) {
	if _, e := os.Stat(filename); os.IsNotExist(e) {
		ioutil.WriteFile(filename, []byte("{}"), 0644)
	}
}

// get currently available controllers
func DetectControllers() {
	ids := ui.AppendGamepadIDs(nil)
	for _, id := range ids {
		controllers[ui.GamepadName(id)] = int(id)
	}
}

// get currently pressed keys
func GetKeysPressed() map[string]bool {
	keys := map[string]bool{}

	for _, k := range inpututil.AppendPressedKeys(nil) {
		if name, ok := keyboard[int(k)]; ok {
			keys[name] = true
		}
	}

	for gp, id := range controllers {
		for _, k := range inpututil.AppendPressedGamepadButtons(ui.GamepadID(id), nil) {
			if name, ok := gamepadbutton[int(k)]; ok {
				keys[gp+":"+name] = true
			}
		}
		for _, k := range inpututil.AppendPressedStandardGamepadButtons(ui.GamepadID(id), nil) {
			if name, ok := gamepad[int(k)]; ok {
				keys[gp+":"+name] = true
			}
		}
		for axis, name := range gamepadaxis {
			val := ui.StandardGamepadAxisValue(ui.GamepadID(id), ui.StandardGamepadAxis(axis))
			if val > 0.5 { // TODO: replace with deadzone
				keys[gp+":"+"+"+name] = true
			}
			if val < -0.5 { // TODO: replace with deadzone
				keys[gp+":"+"-"+name] = true
			}
		}
	}

	return keys
}

// get currently pressed modifiers
func GetModsPressed() map[string]bool {
	mods := map[string]bool{}

	for id, name := range modifiers {
		if ui.IsKeyPressed(ui.Key(id)) {
			mods[name] = true
		}
	}

	return mods
}

func combinations(set []string) [][]string {
	totalCombinations := uint64(1) << uint(len(set))
	subsets := make([][]string, 0)

	for mask := uint64(1); mask < totalCombinations; mask++ {
		subset := make([]string, 0)
		valid := true

		for i, value := range set {
			if mask&(uint64(1)<<uint(i)) == 0 {
				continue
			}

			// Check value against everything already in this subset.
			for _, existing := range subset {
				if strings.Contains(value, existing) ||
					strings.Contains(existing, value) {
					valid = false
					break
				}
			}

			if !valid {
				break
			}

			subset = append(subset, value)
		}

		if valid {
			subsets = append(subsets, subset)
		}
	}

	return subsets
}

// get pressed key combos
func GetKeyCombos(key string, mods []string) [][]string {
	combos := combinations(mods)

	for i, combo := range combos {
		slices.SortFunc(combo, func(a, b string) int {
			return -cmp.Compare(b, a)
		})
		combos[i] = append([]string{strings.Join(combo, "") + key}, append(combo, key)...)
	}
	combos = append(combos, []string{key, key})
	slices.SortFunc(combos, func(a, b []string) int {
		if diff := -cmp.Compare(len(a), len(b)); diff != 0 {
			return diff
		}
		return -cmp.Compare(a[0], b[0])
	})

	return combos
}

// search a keys combos for a valid action and key
func SearchCombos(scope string, key string, mods []string, nextControls *map[string]bool) {
	//search all key combos for possible controls
	combos := GetKeyCombos(key, mods)
	for _, keys := range combos {
		combo := keys[0]
		keys = keys[1:]
		if action, ok := Bindings[scope][combo]; ok {
			//handle action being pressed
			if err := handleBindingPress(action); err != nil {
				log.Printf("%+v\n", err)
			}
			//store that this action is pressed for tracking
			(*nextControls)[action] = true
			delete(prevControls[scope], action)
			break
		}
	}
}

// handle input keys
func HandleInput(scope string) {
	keys := GetKeysPressed()
	mods := GetModsPressed()
	modlist := slices.Collect(maps.Keys(mods))
	slices.SortFunc(modlist, func(a, b string) int {
		return cmp.Compare(b, a)
	})
	nextControls := map[string]bool{}

	//handle each key pressed
	for key, _ := range keys {
		SearchCombos(scope, key, modlist, &nextControls)
	}
	//search modifiers for actions as well
	//do this last to prefer key+mod rather than just mod
	for _, key := range modlist {
		if _, ok := mods[key]; ok {
			key := strings.ReplaceAll(strings.ReplaceAll(key, "Left", ""), "Right", "")
			delete(mods, key)
			delete(mods, key+"Left")
			delete(mods, key+"Right")
		}
		modlist := slices.Collect(maps.Keys(mods))
		slices.SortFunc(modlist, func(a, b string) int {
			return cmp.Compare(b, a)
		})
		SearchCombos(scope, key, modlist, &nextControls)
	}

	//handle button releases
	for control, _ := range prevControls[scope] {
		if err := handleBindingRelease(control); err != nil {
			log.Printf("%+v\n", err)
		}
	}
	//update previous pressed
	prevControls[scope] = nextControls

	return
}

// handle a binding action being pressed
func handleBindingPress(action string) error {
	if binding, ok := Actions[action]; ok {
		if !binding.Pressed {
			binding.Pressed = true
			if binding.OnPress != nil {
				go (*binding.OnPress)()
			}
		}
	} else {
		return errors.New("Invalid action")
	}
	return nil
}

// handle a binding action being released
func handleBindingRelease(action string) error {
	if binding, ok := Actions[action]; ok {
		if binding.Pressed {
			binding.Pressed = false
			if binding.OnRelease != nil {
				go (*binding.OnRelease)()
			}
		}
	} else {
		return errors.New("Invalid action")
	}
	return nil
}

// bind a key in a scope
func bindKey(scope string, k string, v string) {
	if _, ok := Bindings[scope]; !ok {
		return
	}
	Bindings[scope][k] = v
	Actions[v].Keys[k] = true
}

// unbind a key in a scope
func unbindKey(scope string, k string) {
	if _, ok := Bindings[scope][k]; ok {
		delete(Actions[Bindings[scope][k]].Keys, k)
		delete(Bindings[scope], k)
	}
}

// register an action
func RegisterAction(action string, press *func(), release *func(), overwrite bool) error {
	if _, ok := Actions[action]; ok && !overwrite {
		return errors.New("Already Existing Action")
	}
	Actions[action] = &Binding{
		Keys:      map[string]bool{},
		Pressed:   false,
		OnPress:   press,
		OnRelease: release,
	}

	return nil
}

// TryBindKey tries to bind a key by writing to config.ConfigDir/bindings.json
// Returns true if the keybinding already existed and a possible error
func TryBindKey(scope string, k string, v string, overwrite bool) (bool, error) {
	var e error
	var parsed map[string]map[string]string

	filename := filepath.Join(config.ConfigDir, "bindings.json")
	createBindingsIfNotExist(filename)

	if _, ok := Bindings[scope]; !ok {
		return false, errors.New("Scope does not exist for desired keybind")
	}

	if _, ok := Actions[v]; !ok {
		return false, errors.New("Action does not exist")
	}

	if _, e = os.Stat(filename); e == nil {
		input, err := ioutil.ReadFile(filename)
		if err != nil {
			return false, errors.New("Error reading bindings.json file: " + err.Error())
		}

		err = json5.Unmarshal(input, &parsed)
		if err != nil {
			return false, errors.New("Error reading bindings.json: " + err.Error())
		}

		found := false
		for key := range parsed[scope] {
			if key == k {
				if overwrite {
					parsed[scope][key] = v
				}
				found = true
				break
			}
		}

		if found && !overwrite {
			return true, nil
		} else if !found {
			parsed[scope][k] = v
		}
		if found && overwrite {
			unbindKey(scope, k)
		}

		bindKey(scope, k, v)

		txt, _ := json.MarshalIndent(parsed, "", "    ")
		return found, ioutil.WriteFile(filename, append(txt, '\n'), 0644)
	}
	return false, e
}

// UnbindKey removes the binding for a key from the bindings.json file
func UnbindKey(scope string, k string) error {
	var e error
	var parsed map[string]map[string]string

	if _, ok := Bindings[scope][k]; ok {
		return errors.New("Key does not exist")
	}
	unbindKey(scope, k)

	filename := filepath.Join(config.ConfigDir, "bindings.json")
	createBindingsIfNotExist(filename)
	if _, e = os.Stat(filename); e == nil {
		input, err := ioutil.ReadFile(filename)
		if err != nil {
			return errors.New("Error reading bindings.json file: " + err.Error())
		}

		err = json5.Unmarshal(input, &parsed)
		if err != nil {
			return errors.New("Error reading bindings.json: " + err.Error())
		}

		for key := range parsed[scope] {
			if key == k {
				delete(parsed[scope], key)
				break
			}
		}

		defaults := DefaultBindings[scope]
		if a, ok := defaults[k]; ok {
			bindKey(scope, k, a)
		}

		txt, _ := json.MarshalIndent(parsed, "", "    ")
		return ioutil.WriteFile(filename, append(txt, '\n'), 0644)
	}
	return e
}
