%module libvirtualhid_swig

%{
#include <exception>
#include "third-party/src/include/libvirtualhid/libvirtualhid.hpp"
%}

%include "std_string.i"
%include "std_vector.i"

%ignore lvh::Runtime::create_gamepad;
%ignore lvh::Runtime::create_keyboard;
%ignore lvh::Runtime::create_mouse;
%ignore lvh::Runtime::create_touchscreen;
%ignore lvh::Runtime::create_trackpad;
%ignore lvh::Runtime::create_pen_tablet;
%ignore lvh::GamepadStateAdapter::create;
%ignore lvh::GamepadStateAdapter::GamepadStateAdapter;

%ignore lvh::GamepadCreationResult::gamepad;
%ignore lvh::KeyboardCreationResult::keyboard;
%ignore lvh::MouseCreationResult::mouse;
%ignore lvh::TouchscreenCreationResult::touchscreen;
%ignore lvh::TrackpadCreationResult::trackpad;
%ignore lvh::PenTabletCreationResult::pen_tablet;
%ignore lvh::GamepadAdapterCreationResult::adapter;

%include "third-party/src/include/libvirtualhid/types.hpp"
%include "third-party/src/include/libvirtualhid/report.hpp"
%include "third-party/src/include/libvirtualhid/profiles.hpp"
%include "third-party/src/include/libvirtualhid/runtime.hpp"
%include "third-party/src/include/libvirtualhid/gamepad_adapter.hpp"
%include "third-party/src/include/libvirtualhid/libvirtualhid.hpp"

%inline %{
lvh::GamepadCreationResult* GoCreateGamepad(
    lvh::Runtime* runtime,
    lvh::DeviceProfile* profile
) {
  return new lvh::GamepadCreationResult(
      runtime->create_gamepad(*profile)
  );
}

lvh::Runtime* GoCreateRuntime() {
  lvh::RuntimeOptions options;
  options.backend = lvh::BackendKind::platform_default;
  return lvh::Runtime::create(options).release();
}

lvh::Gamepad* GoReleaseGamepad(lvh::GamepadCreationResult& result) {
  return result.gamepad.release();
}

unsigned long long GoGamepadDeviceID(lvh::Gamepad* gamepad) {
  return static_cast<unsigned long long>(gamepad->device_id());
}

unsigned long long GoGamepadDeviceNodeCount(lvh::Gamepad* gamepad) {
  return static_cast<unsigned long long>(gamepad->device_nodes().size());
}
%}

%newobject GoCreateGamepad;
%newobject GoCreateRuntime;
%newobject GoReleaseGamepad;