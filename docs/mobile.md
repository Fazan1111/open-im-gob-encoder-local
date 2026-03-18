# Build native file for mobile app

## Android

#### Prerequire\*

    - Android studio
    - Install NDK (side by side)
        Setting -> Appearance & Behavior -> Android SDK -> NDK(Side by side) version (21...)

### 1. Set environment

bash:

```
 export ANDROID_SDK_ROOT=$HOME/Library/Android/sdk
 export ANDROID_HOME=$ANDROID_SDK_ROOT
 export NDK_HOME=$ANDROID_SDK_ROOT/ndk/21.4.7075529 // replace with your version
```

### 2. Run build

bash: `make android`

After build success with see out file gobcodec-sources.jar and gobcodec.aar in build/android/

### Available functions

- function
  - DecodeMessage(data []byte) (\*C.uchar, error) {}
  - EncodeMessage(jsonByte []byte) ([]byte, error) {}

## iOS

### 1. Rub build

bash: `make ios`

After build success with see out file gobcodec.xcframework and in build/ios/
