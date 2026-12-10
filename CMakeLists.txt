cmake_minimum_required(VERSION 4.3.0)


project(woodpecker)

#Most of the project uses C++. A couple of pieces use Go.
set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_subdirectory(proto)
#add_subdirectory(woodpecker-supervisord)
#add_subdirectory(woodpecker-networkd)
#add_subdirectory(woodpecker-managementnetd)
add_subdirectory(woodpecker-vmlifecycled)
#add_subdirectory(woodpecker-softwared)
#add_subdirectory(woodpecker-sdksoftwared)
#add_subdirectory(vscode_extensions)
#add_subdirectory(gui)

